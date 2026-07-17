package store

import (
	"context"
	"sync"
)

// Memory is an in-process Store, used for local development and tests
// before the Cosmos DB-backed implementation is wired in Phase 2.
type Memory struct {
	mu   sync.Mutex
	rows []ScoredTransaction
}

func NewMemory() *Memory {
	return &Memory{}
}

func (m *Memory) Save(_ context.Context, st ScoredTransaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows = append(m.rows, st)
	return nil
}

func (m *Memory) Close() error {
	return nil
}

// All returns a snapshot of everything saved so far, for tests/inspection.
func (m *Memory) All() []ScoredTransaction {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ScoredTransaction, len(m.rows))
	copy(out, m.rows)
	return out
}
