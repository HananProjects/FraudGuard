// Package rules implements FraudGuard's rules-based/statistical fraud
// scoring: rolling per-account amount z-score, transaction velocity, and
// geo-velocity ("impossible travel") checks combined into a single weighted
// risk score. This is the core value-proposition of the project - Phase 4
// adds an ML score alongside it, but this package stands on its own.
package rules

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/HananProjects/fraudguard/scoring-service/internal/transaction"
)

// RiskLevel buckets a numeric risk score into a human-readable category.
type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

// Config controls the sensitivity of each check and how they're combined.
// Zero-value Config is not usable - always start from DefaultConfig.
//
// Each component score ramps from 0 (at its Baseline) to 100 (at its Cap/
// Threshold), so ordinary variation below the baseline never contributes
// noise to the combined score. Weights are independent per-component
// severity multipliers - deliberately NOT required to sum to 1 - so that a
// single component maxing out at 100 can cross HighRiskThreshold on its own
// (a lone strong signal, e.g. a wildly outlying amount, should be able to
// flag high risk without needing corroboration from the other checks).
// Multiple simultaneous signals compound additively, up to the 100 cap.
type Config struct {
	// AmountWindowSize is how many recent amounts per account feed the
	// rolling mean/stddev used for the z-score check.
	AmountWindowSize int
	// AmountMinHistory is the minimum number of prior amounts an account
	// needs before the z-score check activates at all (below this, stddev
	// is too noisy/undefined to mean anything). This was previously a
	// hardcoded 3; measurement showed new/infrequent accounts frequently
	// hadn't reached 3 prior transactions by the time an amount outlier hit,
	// silently zeroing the check's contribution for exactly the accounts
	// least likely to be flagged by any other signal. 2 is the lowest value
	// for which meanStddev's population-variance formula is still
	// meaningful (stddev of one sample is undefined).
	AmountMinHistory int
	// AmountZScoreBaseline is the z-score below which amount deviation is
	// treated as ordinary variation (contributes 0).
	AmountZScoreBaseline float64
	// AmountZScoreCap is the z-score at which the amount component maxes out.
	AmountZScoreCap float64
	AmountWeight    float64

	// VelocityWindow is the trailing time window used to count transactions
	// per account.
	VelocityWindow time.Duration
	// VelocityBaseline is the trailing-window transaction count below which
	// velocity is treated as ordinary (contributes 0).
	VelocityBaseline int
	// VelocityThreshold is the transaction count at which the velocity
	// component maxes out.
	VelocityThreshold int
	VelocityWeight    float64

	// InterArrivalBaselineSec/FloorSec/Weight score how suspiciously soon a
	// transaction follows the same account's previous one - complementary
	// to, not a replacement for, the windowed velocity count above. That
	// check structurally cannot flag the first few transactions of a burst
	// (not enough trailing count has accumulated yet); this one can, since
	// it looks at one gap, not a window. Risk rises as the gap shrinks: 0
	// at/above InterArrivalBaselineSec, maxing out at InterArrivalFloorSec.
	InterArrivalBaselineSec float64
	InterArrivalFloorSec    float64
	InterArrivalWeight      float64

	// GeoSpeedBaselineKmh is the implied travel speed below which geo
	// movement is treated as ordinary (e.g. highway driving).
	GeoSpeedBaselineKmh float64
	// ImpossibleSpeedKmh is the implied travel speed at which the geo
	// component maxes out. 900 km/h is roughly commercial-flight speed.
	ImpossibleSpeedKmh float64
	GeoWeight          float64
	// GeoMinElapsed is the minimum time between an account's consecutive
	// transactions before the geo-velocity check applies at all. Below this,
	// a real per-transaction GPS fix wouldn't be precise enough to say
	// anything meaningful about travel speed, and any genuine rapid-fire
	// abuse is already the velocity check's job - without this floor, two
	// unrelated normal transactions landing a few hundred milliseconds apart
	// (common at demo/test event rates) produce nonsensical implied speeds
	// purely from independent location jitter, not real movement.
	GeoMinElapsed time.Duration

	// HighRiskThreshold and MediumRiskThreshold bucket the combined 0-100
	// score into RiskHigh/RiskMedium/RiskLow.
	HighRiskThreshold   float64
	MediumRiskThreshold float64
}

// DefaultConfig returns reasonable starting thresholds, tuned against the
// generator's synthetic anomaly patterns (see scoring_test.go).
func DefaultConfig() Config {
	return Config{
		AmountWindowSize:     20,
		AmountMinHistory:     3,
		AmountZScoreBaseline: 2.5,
		AmountZScoreCap:      4.5,
		AmountWeight:         0.9,

		// Tuned assuming a demo/prod population large enough that any one
		// account's expected trailing-window count sits near VelocityBaseline
		// (natural Poisson clustering shouldn't itself cross VelocityThreshold) -
		// see generator's -accounts flag doc.
		VelocityWindow:    60 * time.Second,
		VelocityBaseline:  3,
		VelocityThreshold: 7,
		VelocityWeight:    0.85,

		// A burst's transactions land ~2s apart by construction (see
		// inject.VelocityBurst); at rate=10/s across 200 accounts, one
		// account's expected inter-arrival time is ~20s, so an 8s baseline
		// leaves comfortable headroom above ordinary Poisson clustering
		// while still well above the 2s floor that maxes the burst pattern
		// out. See CLAUDE.md's Phase 1 rules-engine measurement note for
		// the empirical precision/recall tradeoff this was picked against.
		InterArrivalBaselineSec: 8,
		InterArrivalFloorSec:    2,
		InterArrivalWeight:      0.4,

		GeoSpeedBaselineKmh: 150,
		ImpossibleSpeedKmh:  900,
		GeoWeight:           0.9,
		// 2 minutes: comfortably above typical per-account inter-arrival time
		// in a healthy-sized account pool, so ordinary jitter between two
		// back-to-back purchases doesn't get mistaken for impossible travel.
		GeoMinElapsed: 2 * time.Minute,

		HighRiskThreshold:   75,
		MediumRiskThreshold: 48,
	}
}

// Result is the outcome of scoring one transaction.
type Result struct {
	TransactionID string
	AccountID     string
	RiskScore     float64
	RiskLevel     RiskLevel
	Reasons       []string
}

// accountState holds the rolling history needed to score the next
// transaction for one account. Access is guarded by Engine.mu (a single
// coarse lock is simplest and sufficient at demo-scale volume; a
// per-account lock would be the first optimization if this became a
// bottleneck under load testing in Phase 5).
type accountState struct {
	amounts       []float64
	amountTimes   []time.Time
	hasLast       bool
	lastLat       float64
	lastLong      float64
	lastTimestamp time.Time
}

// Engine holds per-account rolling state in memory and scores incoming
// transactions against it.
//
// Known limitation: state is volatile across process restarts/rescale. It
// relies on Event Hub partition affinity (partitioned by accountId) so a
// single consumer instance sees all of one account's events in order. A
// Redis- or Cosmos-backed shared state store is the upgrade path if the
// service needs to run multiple replicas without partition pinning.
type Engine struct {
	mu     sync.Mutex
	cfg    Config
	states map[string]*accountState
}

func NewEngine(cfg Config) *Engine {
	return &Engine{cfg: cfg, states: make(map[string]*accountState)}
}

// Score evaluates one transaction against its account's rolling state and
// updates that state for subsequent calls. Not safe to call concurrently for
// the same account from multiple goroutines unless they share this Engine
// (the internal lock handles that); it is not safe to share amounts/timestamps
// across different Engine instances.
func (e *Engine) Score(tx transaction.Transaction) Result {
	e.mu.Lock()
	defer e.mu.Unlock()

	st, ok := e.states[tx.AccountID]
	if !ok {
		st = &accountState{}
		e.states[tx.AccountID] = st
	}

	var reasons []string

	amountScore, zscore := e.scoreAmount(st, tx.Amount)
	if zscore > 2.5 {
		reasons = append(reasons, fmt.Sprintf("amount z-score %.2f", zscore))
	}

	velocityScore, count := e.scoreVelocity(st, tx.Timestamp)
	if count >= e.cfg.VelocityThreshold {
		reasons = append(reasons, fmt.Sprintf("%d transactions in trailing %s", count, e.cfg.VelocityWindow))
	}

	interArrivalScore, gapSec, hadPrev := e.scoreInterArrival(st, tx.Timestamp)
	if hadPrev && gapSec <= e.cfg.InterArrivalFloorSec {
		reasons = append(reasons, fmt.Sprintf("%.1fs since this account's previous transaction", gapSec))
	}

	geoScore, speed, hadLast := e.scoreGeo(st, tx)
	if hadLast && speed > e.cfg.ImpossibleSpeedKmh {
		reasons = append(reasons, fmt.Sprintf("implied travel speed %.0f km/h", speed))
	}

	e.updateState(st, tx)

	combined := amountScore*e.cfg.AmountWeight + velocityScore*e.cfg.VelocityWeight +
		interArrivalScore*e.cfg.InterArrivalWeight + geoScore*e.cfg.GeoWeight
	if combined > 100 {
		combined = 100
	}

	level := RiskLow
	if combined >= e.cfg.HighRiskThreshold {
		level = RiskHigh
	} else if combined >= e.cfg.MediumRiskThreshold {
		level = RiskMedium
	}

	return Result{
		TransactionID: tx.ID,
		AccountID:     tx.AccountID,
		RiskScore:     combined,
		RiskLevel:     level,
		Reasons:       reasons,
	}
}

// scoreAmount returns a 0-100 component score and the raw z-score, based on
// how many standard deviations the amount is from the account's rolling mean.
// Returns 0 until enough history has accumulated to compute a meaningful
// stddev, or while the z-score is at/below the configured baseline (ordinary
// variation).
func (e *Engine) scoreAmount(st *accountState, amount float64) (score float64, zscore float64) {
	if len(st.amounts) < e.cfg.AmountMinHistory {
		return 0, 0
	}

	mean, stddev := meanStddev(st.amounts)
	if stddev == 0 {
		return 0, 0
	}

	z := math.Abs(amount-mean) / stddev
	return rampScore(z, e.cfg.AmountZScoreBaseline, e.cfg.AmountZScoreCap), z
}

// scoreVelocity returns a 0-100 component score and the transaction count
// within the trailing velocity window (not including the current transaction).
func (e *Engine) scoreVelocity(st *accountState, now time.Time) (score float64, count int) {
	cutoff := now.Add(-e.cfg.VelocityWindow)
	for _, t := range st.amountTimes {
		if t.After(cutoff) {
			count++
		}
	}
	return rampScore(float64(count), float64(e.cfg.VelocityBaseline), float64(e.cfg.VelocityThreshold)), count
}

// scoreInterArrival returns a 0-100 component score and the elapsed seconds
// since this account's previous transaction. Complementary to scoreVelocity:
// that check needs several transactions in the trailing window before it can
// contribute anything, so it structurally can't flag a burst's first couple
// of transactions - this check needs only the single most recent one, so it
// can. hadPrev is false for an account's first-ever transaction. Reuses
// st.lastTimestamp (already maintained for the geo check) rather than adding
// new state.
func (e *Engine) scoreInterArrival(st *accountState, now time.Time) (score float64, gapSec float64, hadPrev bool) {
	if !st.hasLast {
		return 0, 0, false
	}

	gap := now.Sub(st.lastTimestamp).Seconds()
	if gap < 0 {
		// Out-of-order timestamp; nothing meaningful to say.
		return 0, gap, true
	}
	// Risk rises as the gap shrinks, the opposite direction from rampScore's
	// baseline->cap ramp, so invert onto "how far below baseline" instead.
	if gap >= e.cfg.InterArrivalBaselineSec {
		return 0, gap, true
	}
	return clampScale(e.cfg.InterArrivalBaselineSec-gap, e.cfg.InterArrivalBaselineSec-e.cfg.InterArrivalFloorSec), gap, true
}

// scoreGeo returns a 0-100 component score and the implied travel speed
// (km/h) between the account's last transaction and this one. hadLast is
// false for an account's first-ever transaction, when there's nothing to
// compare against.
func (e *Engine) scoreGeo(st *accountState, tx transaction.Transaction) (score float64, speedKmh float64, hadLast bool) {
	if !st.hasLast {
		return 0, 0, false
	}

	dist := haversineKM(st.lastLat, st.lastLong, tx.Lat, tx.Long)
	elapsed := tx.Timestamp.Sub(st.lastTimestamp)
	if elapsed <= e.cfg.GeoMinElapsed {
		// Out-of-order/duplicate timestamp, or simply too soon to say
		// anything meaningful about travel speed - see GeoMinElapsed doc.
		return 0, 0, true
	}

	speed := dist / elapsed.Hours()
	return rampScore(speed, e.cfg.GeoSpeedBaselineKmh, e.cfg.ImpossibleSpeedKmh), speed, true
}

func (e *Engine) updateState(st *accountState, tx transaction.Transaction) {
	st.amounts = append(st.amounts, tx.Amount)
	st.amountTimes = append(st.amountTimes, tx.Timestamp)
	if len(st.amounts) > e.cfg.AmountWindowSize {
		st.amounts = st.amounts[len(st.amounts)-e.cfg.AmountWindowSize:]
		st.amountTimes = st.amountTimes[len(st.amountTimes)-e.cfg.AmountWindowSize:]
	}

	st.lastLat = tx.Lat
	st.lastLong = tx.Long
	st.lastTimestamp = tx.Timestamp
	st.hasLast = true
}

func meanStddev(values []float64) (mean, stddev float64) {
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean = sum / float64(len(values))

	variance := 0.0
	for _, v := range values {
		d := v - mean
		variance += d * d
	}
	variance /= float64(len(values))

	return mean, math.Sqrt(variance)
}

// rampScore returns 0 for x at or below baseline, scaling linearly to 100 at
// maxAt. Values below baseline are treated as ordinary variation that
// shouldn't contribute to a risk score.
func rampScore(x, baseline, maxAt float64) float64 {
	if x <= baseline {
		return 0
	}
	return clampScale(x-baseline, maxAt-baseline)
}

// clampScale linearly scales x into [0, 100] given a cap at which the score
// reaches 100, clamping below 0 and above the cap.
func clampScale(x, maxAt float64) float64 {
	if maxAt <= 0 {
		return 0
	}
	scaled := (x / maxAt) * 100
	if scaled < 0 {
		return 0
	}
	if scaled > 100 {
		return 100
	}
	return scaled
}

// haversineKM returns the great-circle distance between two lat/long points
// in kilometers.
func haversineKM(lat1, long1, lat2, long2 float64) float64 {
	const earthRadiusKM = 6371.0
	toRad := func(deg float64) float64 { return deg * math.Pi / 180 }

	dLat := toRad(lat2 - lat1)
	dLong := toRad(long2 - long1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLong/2)*math.Sin(dLong/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKM * c
}
