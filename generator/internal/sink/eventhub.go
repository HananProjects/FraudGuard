package sink

import (
	"context"
	"encoding/json"

	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azeventhubs/v2"
	"github.com/HananProjects/fraudguard/generator/internal/transaction"
)

// EventHub sends transactions to an Azure Event Hub, partitioned by
// accountId so a single scoring-service consumer instance sees all of one
// account's events in order (the scoring engine's rolling per-account state
// depends on this - see scoring-service/internal/rules doc comments).
type EventHub struct {
	client *azeventhubs.ProducerClient
}

// NewEventHub connects using a connection string scoped to the Event Hub
// itself (as Terraform's eventhub module provisions via a "send"-only
// authorization rule), not the namespace-level connection string. Because
// that connection string already carries an EntityPath, the SDK requires the
// separate eventHub name argument to be empty (it errors otherwise: "eventHub
// must be an empty string") - eventHubName is only used by the caller to
// validate EVENTHUB_NAME was set, not forwarded here.
func NewEventHub(ctx context.Context, connectionString, eventHubName string) (*EventHub, error) {
	client, err := azeventhubs.NewProducerClientFromConnectionString(connectionString, "", nil)
	if err != nil {
		return nil, err
	}
	return &EventHub{client: client}, nil
}

func (e *EventHub) Send(ctx context.Context, tx transaction.Transaction) error {
	body, err := json.Marshal(tx)
	if err != nil {
		return err
	}

	batch, err := e.client.NewEventDataBatch(ctx, &azeventhubs.EventDataBatchOptions{
		PartitionKey: &tx.AccountID,
	})
	if err != nil {
		return err
	}

	if err := batch.AddEventData(&azeventhubs.EventData{Body: body}, nil); err != nil {
		return err
	}

	return e.client.SendEventDataBatch(ctx, batch, nil)
}

func (e *EventHub) Close() error {
	return e.client.Close(context.Background())
}
