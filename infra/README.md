# infra

Terraform for FraudGuard's Azure resources: resource group, Event Hubs
(ingestion), Cosmos DB (scored-transaction store + change feed leases),
Azure SignalR Service + a relay Function App (realtime dashboard updates),
and a Container Apps environment running the scoring-service.

Validated with `terraform validate` against the real `azurerm` provider
(v4.81), but never applied against a live subscription yet - `az login` plus
a real `scoring_service_image` are needed before a first `apply`. In
practice this is meant to be run via `.github/workflows/deploy.yml`, not by
hand - see that file's header comment for the one-time setup this needs.

## One-time setup (before the first deploy, manual)

1. **Bootstrap remote state** - `infra/bootstrap/` provisions the storage
   account that holds this config's Terraform state (a separate config with
   its own local state, since the main config can't depend on a backend
   that doesn't exist yet):
   ```
   cd bootstrap
   az login
   terraform init
   terraform apply
   terraform output   # note resource_group_name, storage_account_name, container_name
   ```
2. **Azure AD app registration with a federated (OIDC) credential**, trusted
   to this GitHub repo, so `deploy.yml`/`teardown.yml` can authenticate to
   Azure without a stored client secret. Give it Contributor on the
   subscription (or scope tighter to the resource group this config
   creates). See [Microsoft's OIDC guide](https://learn.microsoft.com/azure/developer/github/connect-from-azure).
3. **GitHub repo secrets**: `AZURE_CLIENT_ID`, `AZURE_TENANT_ID`,
   `AZURE_SUBSCRIPTION_ID` (from step 2), `TFSTATE_RESOURCE_GROUP`,
   `TFSTATE_STORAGE_ACCOUNT`, `TFSTATE_CONTAINER` (from step 1's outputs),
   and `VERCEL_TOKEN`/`VERCEL_ORG_ID`/`VERCEL_PROJECT_ID` for the dashboard
   deploy (create the Vercel project once via the Vercel dashboard/CLI first).

## Usage (manual, for local iteration)

```
az login
cp environments/demo/demo.tfvars.example environments/demo/demo.tfvars
# edit demo.tfvars: set scoring_service_image to a real pushed image

terraform init -backend-config="resource_group_name=<from bootstrap>" \
                -backend-config="storage_account_name=<from bootstrap>" \
                -backend-config="container_name=<from bootstrap>" \
                -backend-config="key=fraudguard.tfstate"
terraform plan -var-file=environments/demo/demo.tfvars
terraform apply -var-file=environments/demo/demo.tfvars
```

In CI (`deploy.yml`), the scoring-service image is built and pushed
automatically and passed as `-var`, so `demo.tfvars` is only needed for
manual/local runs.

## Cost note

Everything here scales to zero or sits in a perpetual free tier (Cosmos DB,
Container Apps, SignalR Free_F1, Functions Consumption) except the Event
Hubs namespace, which bills continuously (~$10-20/mo at Basic tier). Per the
project's cost-control decision (see CLAUDE.md), this is meant to be applied
before a demo/interview via `deploy.yml` and destroyed after via
`teardown.yml`, not left running continuously.
