// Package inject generates synthetic transactions, including deliberately
// anomalous ones, so the scoring service's detection logic can be exercised
// and evaluated without real fraud data.
package inject

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/HananProjects/fraudguard/generator/internal/transaction"
)

const (
	AnomalyAmountOutlier    = "amount_outlier"
	AnomalyVelocityBurst    = "velocity_burst"
	AnomalyImpossibleTravel = "impossible_travel"
)

// Account is a simulated account with a "home" location that its normal
// transactions cluster around, so geo-velocity anomalies have a meaningful
// baseline to deviate from.
type Account struct {
	ID       string
	HomeLat  float64
	HomeLong float64
}

var merchants = []string{"merchant-grocery", "merchant-fuel", "merchant-electronics", "merchant-travel", "merchant-dining", "merchant-online-retail"}

// Generator produces transactions using a seeded RNG so runs are reproducible
// for testing and demoing.
type Generator struct {
	rng      *rand.Rand
	accounts []Account
	seq      int
}

func New(seed int64, accounts []Account) *Generator {
	return &Generator{rng: rand.New(rand.NewSource(seed)), accounts: accounts}
}

func (g *Generator) nextID() string {
	g.seq++
	return fmt.Sprintf("tx-%d-%d", time.Now().UnixNano(), g.seq)
}

func (g *Generator) randomAccount() Account {
	return g.accounts[g.rng.Intn(len(g.accounts))]
}

func (g *Generator) randomMerchant() string {
	return merchants[g.rng.Intn(len(merchants))]
}

// jitter returns a small random offset in degrees, roughly keeping a point
// within ~5-8km of a home location for "normal" transactions - small enough
// that independent per-transaction jitter never implies an unrealistic
// travel speed even when two transactions land close together in time.
func (g *Generator) jitter() float64 {
	return (g.rng.Float64() - 0.5) * 0.08
}

// Normal produces one ordinary, non-anomalous transaction for a random
// account, with amount and location clustered around realistic values.
func (g *Generator) Normal() transaction.Transaction {
	acct := g.randomAccount()
	// Typical purchase amounts skew low with an occasional larger one -
	// lognormal-ish via exponentiating a normal sample.
	amount := math.Round(math.Exp(g.rng.NormFloat64()*0.6+3.2)*100) / 100

	return transaction.Transaction{
		ID:         g.nextID(),
		AccountID:  acct.ID,
		Amount:     amount,
		Currency:   "CAD",
		MerchantID: g.randomMerchant(),
		Lat:        acct.HomeLat + g.jitter(),
		Long:       acct.HomeLong + g.jitter(),
		Timestamp:  time.Now(),
	}
}

// AmountOutlier produces a transaction with an amount far outside the
// account's normal range, tagged for downstream evaluation.
func (g *Generator) AmountOutlier() transaction.Transaction {
	tx := g.Normal()
	tx.ID = g.nextID()
	// 20-50x a typical large-normal transaction.
	tx.Amount = math.Round((2000+g.rng.Float64()*8000)*100) / 100
	tx.InjectedAnomaly = AnomalyAmountOutlier
	return tx
}

// VelocityBurst produces n transactions for the same account within a short
// (sub-minute) time window, simulating rapid-fire card usage.
func (g *Generator) VelocityBurst(n int) []transaction.Transaction {
	acct := g.randomAccount()
	base := time.Now()
	txs := make([]transaction.Transaction, 0, n)
	for i := 0; i < n; i++ {
		txs = append(txs, transaction.Transaction{
			ID:              g.nextID(),
			AccountID:       acct.ID,
			Amount:          math.Round((10+g.rng.Float64()*200)*100) / 100,
			Currency:        "CAD",
			MerchantID:      g.randomMerchant(),
			Lat:             acct.HomeLat + g.jitter(),
			Long:            acct.HomeLong + g.jitter(),
			Timestamp:       base.Add(time.Duration(i) * 2 * time.Second),
			InjectedAnomaly: AnomalyVelocityBurst,
		})
	}
	return txs
}

// ImpossibleTravel produces two transactions for the same account that are
// geographically far apart but only seconds/minutes apart in time - farther
// than any real traveler could cover in that window.
func (g *Generator) ImpossibleTravel() []transaction.Transaction {
	acct := g.randomAccount()
	now := time.Now()

	first := transaction.Transaction{
		ID:              g.nextID(),
		AccountID:       acct.ID,
		Amount:          math.Round((20+g.rng.Float64()*100)*100) / 100,
		Currency:        "CAD",
		MerchantID:      g.randomMerchant(),
		Lat:             acct.HomeLat,
		Long:            acct.HomeLong,
		Timestamp:       now,
		InjectedAnomaly: AnomalyImpossibleTravel,
	}

	// Offset by roughly a hemisphere's width, minutes later - not physically
	// reachable at any commercial travel speed.
	second := transaction.Transaction{
		ID:              g.nextID(),
		AccountID:       acct.ID,
		Amount:          math.Round((20+g.rng.Float64()*100)*100) / 100,
		Currency:        "CAD",
		MerchantID:      g.randomMerchant(),
		Lat:             -acct.HomeLat,
		Long:            math.Mod(acct.HomeLong+150, 180),
		Timestamp:       now.Add(time.Duration(3+g.rng.Intn(5)) * time.Minute),
		InjectedAnomaly: AnomalyImpossibleTravel,
	}

	return []transaction.Transaction{first, second}
}

// HaversineKM returns the great-circle distance between two points in
// kilometers. Used by tests to assert injected impossible-travel pairs are
// actually far apart.
func HaversineKM(lat1, long1, lat2, long2 float64) float64 {
	const earthRadiusKM = 6371.0
	toRad := func(deg float64) float64 { return deg * math.Pi / 180 }

	dLat := toRad(lat2 - lat1)
	dLong := toRad(long2 - long1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLong/2)*math.Sin(dLong/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKM * c
}
