// Package sink abstracts where generated transactions are delivered, so the
// generator can run against stdout locally and against Event Hubs once
// deployed, without changing the generation logic.
package sink

import (
	"context"

	"github.com/HananProjects/fraudguard/generator/internal/transaction"
)

// Sink delivers a single transaction to a destination.
type Sink interface {
	Send(ctx context.Context, tx transaction.Transaction) error
	Close() error
}
