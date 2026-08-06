package rules

import (
	"testing"
	"time"

	"github.com/HananProjects/fraudguard/scoring-service/internal/transaction"
)

func tx(account string, amount, lat, long float64, ts time.Time) transaction.Transaction {
	return transaction.Transaction{
		ID:        "tx-" + ts.String(),
		AccountID: account,
		Amount:    amount,
		Lat:       lat,
		Long:      long,
		Timestamp: ts,
	}
}

func TestNormalTransactionsStayLowRisk(t *testing.T) {
	e := NewEngine(DefaultConfig())
	base := time.Now()

	var last Result
	for i := 0; i < 15; i++ {
		last = e.Score(tx("acct-1", 20+float64(i%5), 52.13, -106.67, base.Add(time.Duration(i)*time.Minute)))
	}

	if last.RiskLevel != RiskLow {
		t.Fatalf("expected steady low-variance spending to stay low risk, got %s (score %.1f, reasons %v)", last.RiskLevel, last.RiskScore, last.Reasons)
	}
}

func TestAmountOutlierFlaggedHighRisk(t *testing.T) {
	e := NewEngine(DefaultConfig())
	base := time.Now()

	// Build up a stable baseline of small amounts.
	for i := 0; i < 10; i++ {
		e.Score(tx("acct-1", 20+float64(i%3), 52.13, -106.67, base.Add(time.Duration(i)*time.Hour)))
	}

	outlier := e.Score(tx("acct-1", 5000, 52.13, -106.67, base.Add(11*time.Hour)))

	if outlier.RiskLevel != RiskHigh {
		t.Fatalf("expected amount outlier to be flagged high risk, got %s (score %.1f, reasons %v)", outlier.RiskLevel, outlier.RiskScore, outlier.Reasons)
	}
	if len(outlier.Reasons) == 0 {
		t.Fatalf("expected at least one reason for the high-risk flag")
	}
}

func TestVelocityBurstFlaggedHighRisk(t *testing.T) {
	e := NewEngine(DefaultConfig())
	base := time.Now()

	var last Result
	for i := 0; i < 8; i++ {
		last = e.Score(tx("acct-2", 30, 52.13, -106.67, base.Add(time.Duration(i)*2*time.Second)))
	}

	if last.RiskLevel != RiskHigh && last.RiskLevel != RiskMedium {
		t.Fatalf("expected rapid-fire transactions to be flagged at least medium risk, got %s (score %.1f)", last.RiskLevel, last.RiskScore)
	}
}

func TestImpossibleTravelFlaggedHighRisk(t *testing.T) {
	e := NewEngine(DefaultConfig())
	base := time.Now()

	e.Score(tx("acct-3", 30, 52.13, -106.67, base))                             // Saskatoon
	second := e.Score(tx("acct-3", 30, -52.13, 43.33, base.Add(5*time.Minute))) // far away, minutes later

	if second.RiskLevel != RiskHigh {
		t.Fatalf("expected impossible-travel pair to be flagged high risk, got %s (score %.1f, reasons %v)", second.RiskLevel, second.RiskScore, second.Reasons)
	}
}

func TestFirstTransactionForAccountHasNoGeoOrAmountHistory(t *testing.T) {
	e := NewEngine(DefaultConfig())
	result := e.Score(tx("acct-new", 999999, 52.13, -106.67, time.Now()))

	// With no history, amount and geo components can't fire - only a
	// (non-triggering) velocity count of zero applies. Should not crash and
	// should not spuriously flag high risk off a single data point.
	if result.RiskLevel == RiskHigh {
		t.Fatalf("expected first-ever transaction to not be high risk absent any history, got score %.1f reasons %v", result.RiskScore, result.Reasons)
	}
}

func TestAccountsAreScoredIndependently(t *testing.T) {
	e := NewEngine(DefaultConfig())
	base := time.Now()

	for i := 0; i < 10; i++ {
		e.Score(tx("acct-a", 20, 52.13, -106.67, base.Add(time.Duration(i)*time.Hour)))
	}
	// A single normal-for-B transaction shouldn't inherit account A's baseline.
	result := e.Score(tx("acct-b", 20, 52.13, -106.67, base))
	if result.RiskLevel == RiskHigh {
		t.Fatalf("expected independent account to not be penalized by another account's history, got %s", result.RiskLevel)
	}
}

func TestRapidSuccessionContributesRiskBeforeVelocityCountFires(t *testing.T) {
	// Regression test for the InterArrival check: velocity count alone
	// needs several transactions in the trailing window before it
	// contributes anything (DefaultConfig's VelocityBaseline is 3), so a
	// burst's first couple of transactions were previously invisible to
	// the engine. InterArrival looks at a single gap, not a window, so it
	// should register risk here even though velocity count (1, from the
	// prior transaction) is still below baseline and contributing 0.
	e := NewEngine(DefaultConfig())
	base := time.Now()

	e.Score(tx("acct-5", 30, 52.13, -106.67, base))
	second := e.Score(tx("acct-5", 30, 52.13, -106.67, base.Add(2*time.Second)))

	if second.RiskScore <= 0 {
		t.Fatalf("expected a 2-second gap to contribute nonzero risk via InterArrival even with velocity count still below baseline, got score %.1f", second.RiskScore)
	}
}

func TestInterArrivalAtBaselineDoesNotContribute(t *testing.T) {
	e := NewEngine(DefaultConfig())
	base := time.Now()

	e.Score(tx("acct-6", 30, 52.13, -106.67, base))
	second := e.Score(tx("acct-6", 30, 52.13, -106.67, base.Add(8*time.Second)))

	if second.RiskLevel != RiskLow {
		t.Fatalf("expected a gap at the InterArrival baseline (8s) to stay low risk, got %s (score %.1f)", second.RiskLevel, second.RiskScore)
	}
}

func TestJitterWithinSecondsIsNotFlaggedAsImpossibleTravel(t *testing.T) {
	// Regression test: at high event rates, independent per-transaction
	// location jitter for the same account can land tens of km apart within
	// a fraction of a second of the previous transaction, purely by chance -
	// this must not be scored as impossible travel (GeoMinElapsed exists to
	// prevent exactly this).
	e := NewEngine(DefaultConfig())
	base := time.Now()

	e.Score(tx("acct-4", 30, 52.13, -106.67, base))
	second := e.Score(tx("acct-4", 30, 52.50, -107.00, base.Add(200*time.Millisecond)))

	if second.RiskLevel == RiskHigh {
		t.Fatalf("expected sub-second location jitter to not be flagged high risk, got score %.1f reasons %v", second.RiskScore, second.Reasons)
	}
}

func TestClampScale(t *testing.T) {
	cases := []struct {
		x, maxAt, want float64
	}{
		{0, 10, 0},
		{5, 10, 50},
		{10, 10, 100},
		{20, 10, 100},
		{-5, 10, 0},
		{5, 0, 0},
	}
	for _, c := range cases {
		got := clampScale(c.x, c.maxAt)
		if got != c.want {
			t.Errorf("clampScale(%v, %v) = %v, want %v", c.x, c.maxAt, got, c.want)
		}
	}
}
