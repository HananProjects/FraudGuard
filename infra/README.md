# infra

Terraform for FraudGuard's Azure resources: resource group, Event Hubs
(ingestion), Cosmos DB (scored-transaction store), and a Container Apps
environment running the scoring-service.

Validated with `terraform validate` against the real `azurerm` provider
(v4.81), but never applied against a live subscription yet - `az login` plus
a real `scoring_service_image` are needed before a first `apply`.

## Usage

```
az login
cp environments/demo/demo.tfvars.example environments/demo/demo.tfvars
# edit demo.tfvars: set scoring_service_image to a real pushed image

terraform init
terraform plan -var-file=environments/demo/demo.tfvars
terraform apply -var-file=environments/demo/demo.tfvars
```

## Cost note

Everything here scales to zero or sits in a perpetual free tier (Cosmos DB,
Container Apps) except the Event Hubs namespace, which bills continuously
(~$10-20/mo at Basic tier). Per the project's cost-control decision (see
CLAUDE.md), this is meant to be applied before a demo/interview and
destroyed after (`terraform destroy`), not left running - Phase 3 wires that
up as a GitHub Actions workflow pair.
