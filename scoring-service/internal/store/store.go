// Package store abstracts where scored transactions are persisted, so the
// scoring service can run against an in-memory store locally and against
// Cosmos DB once deployed, without changing the scoring logic.
package store

import (
	"context"

	"github.com/HananProjects/fraudguard/scoring-service/internal/rules"
	"github.com/HananProjects/fraudguard/scoring-service/internal/transaction"
)

// ScoredTransaction is a transaction paired with its risk assessment - the
// document shape written to the store (Cosmos DB, in production).
type ScoredTransaction struct {
	Transaction transaction.Transaction
	Result      rules.Result
}

// Store persists scored transactions.
type Store interface {
	Save(ctx context.Context, st ScoredTransaction) error
	Close() error
}
