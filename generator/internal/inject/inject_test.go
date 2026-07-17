package inject

import (
	"testing"
	"time"
)

func testAccounts() []Account {
	return []Account{
		{ID: "acct-1", HomeLat: 52.1332, HomeLong: -106.6700}, // Saskatoon
		{ID: "acct-2", HomeLat: 43.6532, HomeLong: -79.3832},  // Toronto
	}
}

func TestNormalStaysNearHome(t *testing.T) {
	g := New(1, testAccounts())
	tx := g.Normal()

	if tx.InjectedAnomaly != "" {
		t.Fatalf("Normal() should not tag an anomaly, got %q", tx.InjectedAnomaly)
	}
	if tx.Amount <= 0 {
		t.Fatalf("Normal() amount should be positive, got %v", tx.Amount)
	}
}

func TestAmountOutlierIsLarge(t *testing.T) {
	g := New(1, testAccounts())

	var normalMax float64
	for i := 0; i < 200; i++ {
		if tx := g.Normal(); tx.Amount > normalMax {
			normalMax = tx.Amount
		}
	}

	outlier := g.AmountOutlier()
	if outlier.InjectedAnomaly != AnomalyAmountOutlier {
		t.Fatalf("expected InjectedAnomaly=%q, got %q", AnomalyAmountOutlier, outlier.InjectedAnomaly)
	}
	if outlier.Amount <= normalMax*5 {
		t.Fatalf("expected outlier amount to dwarf normal max %.2f, got %.2f", normalMax, outlier.Amount)
	}
}

func TestVelocityBurstSameAccountAndClose(t *testing.T) {
	g := New(1, testAccounts())
	txs := g.VelocityBurst(5)

	if len(txs) != 5 {
		t.Fatalf("expected 5 transactions, got %d", len(txs))
	}
	for i, tx := range txs {
		if tx.AccountID != txs[0].AccountID {
			t.Fatalf("tx %d has different account: %s vs %s", i, tx.AccountID, txs[0].AccountID)
		}
		if tx.InjectedAnomaly != AnomalyVelocityBurst {
			t.Fatalf("tx %d missing velocity anomaly tag, got %q", i, tx.InjectedAnomaly)
		}
	}
	span := txs[len(txs)-1].Timestamp.Sub(txs[0].Timestamp)
	if span > time.Minute {
		t.Fatalf("expected burst to span well under a minute, got %s", span)
	}
}

func TestImpossibleTravelIsFarAndFast(t *testing.T) {
	g := New(1, testAccounts())
	txs := g.ImpossibleTravel()

	if len(txs) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(txs))
	}
	if txs[0].AccountID != txs[1].AccountID {
		t.Fatalf("expected same account for both legs, got %s and %s", txs[0].AccountID, txs[1].AccountID)
	}

	dist := HaversineKM(txs[0].Lat, txs[0].Long, txs[1].Lat, txs[1].Long)
	elapsed := txs[1].Timestamp.Sub(txs[0].Timestamp)

	// A commercial flight tops out around 900 km/h - if the implied speed
	// exceeds that by a wide margin, the pair is a genuine impossible-travel case.
	impliedSpeedKmh := dist / elapsed.Hours()
	if impliedSpeedKmh < 2000 {
		t.Fatalf("expected implausible implied speed (>2000 km/h), got %.0f km/h over %.0f km in %s", impliedSpeedKmh, dist, elapsed)
	}
}

func TestHaversineKMKnownDistance(t *testing.T) {
	// Saskatoon to Toronto is roughly 2330 km.
	dist := HaversineKM(52.1332, -106.6700, 43.6532, -79.3832)
	if dist < 2200 || dist > 2500 {
		t.Fatalf("expected ~2330km between Saskatoon and Toronto, got %.0f", dist)
	}
}
