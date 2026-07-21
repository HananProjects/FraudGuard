// Command scoring-service consumes transaction events and scores them for
// fraud risk. Locally (no Azure env vars set) it reads newline-delimited
// JSON from stdin and writes to an in-memory store, for the Phase 1 dev
// loop. When EVENTHUB_CONNECTION_STRING/COSMOS_ENDPOINT are present - as
// Terraform's container_app module sets them on the deployed service - it
// switches to a real Event Hubs consumer and Cosmos DB writer, with no code
// changes needed at the call site since both are the same ingest/store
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

// eventHubConsumerGroup: Basic tier (see infra/modules/eventhub) only
// supports the built-in $Default consumer group, so this must stay $Default
// unless the namespace is upgraded to Standard tier.
const eventHubConsumerGroup = "$Default"

// outputRow is the JSON shape printed to stdout per scored transaction -
// intentionally flat and dashboard-friendly, and doubles as the service's
// log output when deployed (Container Apps captures stdout).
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

	st, err := newStore()
	if err != nil {
		fmt.Fprintf(os.Stderr, "scoring-service: %v\n", err)
		os.Exit(1)
	}
	defer st.Close()

	handle := func(tx transaction.Transaction) {
		result := engine.Score(tx)

		if err := st.Save(ctx, store.ScoredTransaction{Transaction: tx, Result: result}); err != nil {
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
	}

	ingestErr := runIngest(ctx, handle)
	if ingestErr != nil && ingestErr != context.Canceled {
		fmt.Fprintf(os.Stderr, "scoring-service: ingest error: %v\n", ingestErr)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "scoring-service: shutting down")
}

// runIngest picks stdin or Event Hubs based on whether EVENTHUB_CONNECTION_STRING
// is set - the exact env var Terraform's container_app module injects, so no
// separate mode flag is needed to keep in sync with infrastructure.
func runIngest(ctx context.Context, handle func(transaction.Transaction)) error {
	connStr := os.Getenv("EVENTHUB_CONNECTION_STRING")
	if connStr == "" {
		fmt.Fprintln(os.Stderr, "scoring-service: reading transactions from stdin (local dev)...")
		return ingest.FromStdin(ctx, os.Stdin, handle)
	}

	hubName := os.Getenv("EVENTHUB_NAME")
	if hubName == "" {
		return fmt.Errorf("EVENTHUB_CONNECTION_STRING is set but EVENTHUB_NAME is missing")
	}
	fmt.Fprintf(os.Stderr, "scoring-service: reading from Event Hub %q (consumer group %q)...\n", hubName, eventHubConsumerGroup)
	return ingest.FromEventHub(ctx, connStr, hubName, eventHubConsumerGroup, handle)
}

// newStore picks Cosmos DB or an in-memory store based on whether
// COSMOS_ENDPOINT is set, mirroring runIngest's approach.
func newStore() (store.Store, error) {
	endpoint := os.Getenv("COSMOS_ENDPOINT")
	if endpoint == "" {
		fmt.Fprintln(os.Stderr, "scoring-service: using in-memory store (local dev)")
		return store.NewMemory(), nil
	}

	key := os.Getenv("COSMOS_KEY")
	database := os.Getenv("COSMOS_DATABASE")
	containerName := os.Getenv("COSMOS_CONTAINER")
	if key == "" || database == "" || containerName == "" {
		return nil, fmt.Errorf("COSMOS_ENDPOINT is set but COSMOS_KEY/COSMOS_DATABASE/COSMOS_CONTAINER is missing")
	}

	fmt.Fprintf(os.Stderr, "scoring-service: using Cosmos DB store (%s/%s)\n", database, containerName)
	return store.NewCosmos(endpoint, key, database, containerName)
}
