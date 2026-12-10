# FraudGuard

Real-time fraud detection on Azure. A Go generator streams card transactions into Event Hubs, a Go scoring service flags anomalies as they arrive, and a Next.js dashboard shows each risk-scored transaction live, with no polling.

```mermaid
flowchart LR
    G[Generator<br/>Go] -->|transactions| EH[Azure Event Hubs<br/>partitioned by account]
    EH --> S[Scoring service<br/>Go · Container Apps<br/>KEDA scales on lag]
    S --> C[(Cosmos DB)]
    C -->|change feed| F[Azure Function]
    F --> R[Azure SignalR] --> D[Next.js dashboard]
```

## How scoring works

The scoring service keeps rolling statistics per account and combines three checks into one weighted risk score:

- **Amount**: a z-score against the account's own spending history
- **Velocity**: bursts of transactions inside a short window
- **Impossible travel**: two transactions too far apart to cover in the time between them

The generator can inject each pattern on demand (`-mode=amount|velocity|geo|random`), so every flag can be checked against ground truth. The rules-only baseline measures **precision ~0.50, recall ~0.64** on injected anomalies (1,500 ticks, 200 accounts, seed 99). That gap is what the planned ML stage is for. The reasoning behind the weights and thresholds is in `scoring-service/internal/rules/scoring.go`.

## Infrastructure

- **Terraform for everything**: Event Hubs, Container Apps, Cosmos DB, Functions and SignalR, as modules with remote state (`infra/`)
- **GitHub Actions with OIDC** to Azure, so no cloud credentials are stored in the repo or in secrets
  - `ci.yml`: build, vet, test, typecheck and `terraform validate` on every push
  - `deploy.yml`: build and push the image, `terraform apply`, deploy the Functions and the dashboard
  - `teardown.yml`: `terraform destroy`, so the one always-billed resource (Event Hubs) doesn't run between demos
- **Local mode needs no Azure.** Each service switches to Event Hubs or Cosmos only when their env vars are set.

## Run it locally

```bash
cd generator && go build -o /tmp/fg-generator . && cd ..
cd scoring-service && go test ./... && go build -o /tmp/fg-scoring . && cd ..
cd dashboard && npm install && npm run dev        # http://localhost:3000

# second terminal: pipe scored transactions into the dashboard
/tmp/fg-generator -mode=random -rate=8 -count=500 -seed=42 \
  | /tmp/fg-scoring \
  | node dashboard/scripts/feed.mjs http://localhost:3000/api/ingest
```

## Layout

| Path | What |
|---|---|
| `generator/` | Go CLI that makes synthetic transactions, with anomaly injection |
| `scoring-service/` | Go scoring microservice: rules, Event Hubs ingest, Cosmos store |
| `functions/` | Azure Functions (TypeScript): change feed to SignalR, negotiate endpoint |
| `dashboard/` | Next.js live dashboard with sign-in and severity badges |
| `infra/` | Terraform modules, bootstrap and environments |

## Roadmap

- [x] MVP pipeline, verified end to end locally
- [x] Real Event Hubs and Cosmos wiring, real-time SignalR path, full Terraform, OIDC CI/CD
- [ ] Observability (OpenTelemetry and App Insights), alert notifications
- [ ] ML scoring stage (Isolation Forest exported to ONNX) to lift precision over the rules baseline
- [ ] Load and chaos testing

**Known limitation:** scoring state lives in memory, and the consumer has no checkpoint store, so the service runs as a single replica for now. Redis for state and a Blob-backed processor for checkpoints are the upgrade path, as noted in the code.
