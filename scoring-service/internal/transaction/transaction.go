// Package transaction mirrors the event shape produced by the generator.
// Kept as a separate definition (not a shared module) since scoring-service
// and generator are independently deployable Go modules.
package transaction

import "time"

// Transaction is a single financial transaction event received from Event
// Hubs (or, in local dev, read from stdin).
type Transaction struct {
	ID              string    `json:"id"`
	AccountID       string    `json:"accountId"`
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	MerchantID      string    `json:"merchantId"`
	Lat             float64   `json:"lat"`
	Long            float64   `json:"long"`
	Timestamp       time.Time `json:"timestamp"`
	InjectedAnomaly string    `json:"injectedAnomaly,omitempty"`
}
