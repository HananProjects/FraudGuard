// Command scoring-service consumes transaction events and scores them for
// fraud risk. In Phase 1 it reads newline-delimited JSON from stdin (piped
// from the generator) and writes scored results as JSON to stdout, backed by
// an in-memory store; Phase 2 swaps stdin/stdout for a real Event Hubs
// consumer and Cosmos DB writer behind the same ingest.FromStdin/store.Store
// interfaces.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/HananProjects/fraudguard/scoring-service/internal/ingest"
	"github.com/HananProjects/fraudguard/scoring-service/internal/rules"
	"github.com/HananProjects/fraudguard/scoring-service/internal/store"
	"github.com/HananProjects/fraudguard/scoring-service/internal/transaction"
)

// outputRow is the JSON shape printed to stdout per scored transaction -
// intentionally flat and dashboard-friendly.
type outputRow struct {
	TransactionID   string          `json:"transactionId"`
	AccountID       string          `json:"accountId"`
	Amount          float64         `json:"amount"`
	RiskScore       float64         `json:"riskScore"`
	RiskLevel       rules.RiskLevel `json:"riskLevel"`
	Reasons         []string        `json:"reasons,omitempty"`
	InjectedAnomaly string          `json:"injectedAnomaly,omitempty"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	engine := rules.NewEngine(rules.DefaultConfig())
	memStore := store.NewMemory()
	defer memStore.Close()

	fmt.Fprintln(os.Stderr, "scoring-service: reading transactions from stdin...")

	err := ingest.FromStdin(ctx, os.Stdin, func(tx transaction.Transaction) {
		result := engine.Score(tx)

		if err := memStore.Save(ctx, store.ScoredTransaction{Transaction: tx, Result: result}); err != nil {
			fmt.Fprintf(os.Stderr, "scoring-service: failed to save scored transaction: %v\n", err)
		}

		row := outputRow{
			TransactionID:   result.TransactionID,
			AccountID:       result.AccountID,
			Amount:          tx.Amount,
			RiskScore:       result.RiskScore,
			RiskLevel:       result.RiskLevel,
			Reasons:         result.Reasons,
			InjectedAnomaly: tx.InjectedAnomaly,
		}
		b, err := json.Marshal(row)
		if err != nil {
			fmt.Fprintf(os.Stderr, "scoring-service: failed to marshal result: %v\n", err)
			return
		}
		fmt.Println(string(b))
	})

	if err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "scoring-service: ingest error: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "scoring-service: shutting down")
}
