package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azeventhubs/v2"
	"github.com/HananProjects/fraudguard/scoring-service/internal/transaction"
)

// FromEventHub consumes every partition of an Event Hub in parallel and
// invokes handle for each transaction, until ctx is cancelled.
//
// Known limitation: this reads directly via PartitionClient rather than the
// SDK's higher-level Processor, so there is no persistent checkpoint store
// (e.g. Blob Storage) coordinating partition ownership across replicas. That
// means: (1) each consumer instance always starts from the latest offset on
// restart - a redeploy loses in-flight events rather than resuming, and (2)
// running more than one replica would have every replica read every
// partition rather than sharing them, causing duplicate processing. This is
// consistent with the scoring engine's own documented limitation (in-memory,
// single-consumer-per-partition state) - a Blob-backed Processor is the
// upgrade path for both if the service ever needs to run >1 replica for real.
// eventHubName is unused here (not just unforwarded): connectionString
// (Terraform's entity-scoped "listen" authorization rule) already carries an
// EntityPath, and the SDK errors ("eventHub must be an empty string") if a
// non-empty name is also passed - it's validated by the caller instead.
func FromEventHub(ctx context.Context, connectionString, eventHubName, consumerGroup string, handle func(transaction.Transaction)) error {
	client, err := azeventhubs.NewConsumerClientFromConnectionString(connectionString, "", consumerGroup, nil)
	if err != nil {
		return fmt.Errorf("connect to event hub: %w", err)
	}
	defer client.Close(context.Background())

	props, err := client.GetEventHubProperties(ctx, nil)
	if err != nil {
		return fmt.Errorf("get event hub properties: %w", err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(props.PartitionIDs))

	for _, partitionID := range props.PartitionIDs {
		wg.Add(1)
		go func(partitionID string) {
			defer wg.Done()
			if err := consumePartition(ctx, client, partitionID, handle); err != nil {
				errCh <- fmt.Errorf("partition %s: %w", partitionID, err)
			}
		}(partitionID)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

func consumePartition(ctx context.Context, client *azeventhubs.ConsumerClient, partitionID string, handle func(transaction.Transaction)) error {
	latest := true
	partitionClient, err := client.NewPartitionClient(partitionID, &azeventhubs.PartitionClientOptions{
		StartPosition: azeventhubs.StartPosition{Latest: &latest},
	})
	if err != nil {
		return err
	}
	defer partitionClient.Close(context.Background())

	for {
		events, err := partitionClient.ReceiveEvents(ctx, 100, nil)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}

		for _, event := range events {
			var tx transaction.Transaction
			if err := json.Unmarshal(event.Body, &tx); err != nil {
				fmt.Fprintf(os.Stderr, "ingest: skipping malformed event on partition %s: %v\n", partitionID, err)
				continue
			}
			handle(tx)
		}
	}
}
