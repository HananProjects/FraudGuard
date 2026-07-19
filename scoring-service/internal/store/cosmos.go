package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/data/azcosmos"
)

// cosmosDocument is the flat shape written to Cosmos - "id" and the
// partition key field ("accountId", matching the container's
// partition_key_paths = ["/accountId"] in Terraform) are required by Cosmos
// itself; the rest mirrors ScoredTransaction for the change feed/dashboard
// to consume directly without any further joining.
type cosmosDocument struct {
	ID              string    `json:"id"`
	AccountID       string    `json:"accountId"`
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	MerchantID      string    `json:"merchantId"`
	Lat             float64   `json:"lat"`
	Long            float64   `json:"long"`
	Timestamp       time.Time `json:"timestamp"`
	InjectedAnomaly string    `json:"injectedAnomaly,omitempty"`
	RiskScore       float64   `json:"riskScore"`
	RiskLevel       string    `json:"riskLevel"`
	Reasons         []string  `json:"reasons,omitempty"`
}

// Cosmos is the production Store, writing scored transactions to Azure
// Cosmos DB. Its container has change feed enabled by default (Cosmos SQL
// API containers do, with no config needed), which the Phase 2 Azure
// Function reads to push updates to the dashboard.
type Cosmos struct {
	container *azcosmos.ContainerClient
}

// NewCosmos connects using account-key auth, matching the key Terraform's
// cosmos module outputs (COSMOS_ENDPOINT / COSMOS_KEY env vars on the
// deployed container app).
func NewCosmos(endpoint, key, database, containerName string) (*Cosmos, error) {
	cred, err := azcosmos.NewKeyCredential(key)
	if err != nil {
		return nil, err
	}
	client, err := azcosmos.NewClientWithKey(endpoint, cred, nil)
	if err != nil {
		return nil, err
	}
	container, err := client.NewContainer(database, containerName)
	if err != nil {
		return nil, err
	}
	return &Cosmos{container: container}, nil
}

func (c *Cosmos) Save(ctx context.Context, st ScoredTransaction) error {
	doc := cosmosDocument{
		ID:              st.Transaction.ID,
		AccountID:       st.Transaction.AccountID,
		Amount:          st.Transaction.Amount,
		Currency:        st.Transaction.Currency,
		MerchantID:      st.Transaction.MerchantID,
		Lat:             st.Transaction.Lat,
		Long:            st.Transaction.Long,
		Timestamp:       st.Transaction.Timestamp,
		InjectedAnomaly: st.Transaction.InjectedAnomaly,
		RiskScore:       st.Result.RiskScore,
		RiskLevel:       string(st.Result.RiskLevel),
		Reasons:         st.Result.Reasons,
	}

	body, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	pk := azcosmos.NewPartitionKeyString(st.Transaction.AccountID)
	_, err = c.container.UpsertItem(ctx, pk, body, nil)
	return err
}

func (c *Cosmos) Close() error {
	return nil
}
