// Package transaction defines the event shape shared by the generator,
// the scoring service, and (eventually) the dashboard.
package transaction

import "time"

// Transaction is a single simulated financial transaction event.
type Transaction struct {
	ID         string    `json:"id"`
	AccountID  string    `json:"accountId"`
	Amount     float64   `json:"amount"`
	Currency   string    `json:"currency"`
	MerchantID string    `json:"merchantId"`
	Lat        float64   `json:"lat"`
	Long       float64   `json:"long"`
	Timestamp  time.Time `json:"timestamp"`

	// InjectedAnomaly is non-empty only in synthetic test data, naming which
	// anomaly pattern (if any) was deliberately injected. Never set by real
	// traffic; used downstream to score detection precision/recall.
	InjectedAnomaly string `json:"injectedAnomaly,omitempty"`
}
