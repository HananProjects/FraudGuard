# FraudGuard

Real-time fraud/anomaly detection pipeline on Azure. A synthetic transaction
generator streams events through Azure Event Hubs into a Go scoring service
(rules-based, later ML-augmented), with results surfaced live on a Next.js
dashboard.

Built as a portfolio project to demonstrate Azure cloud architecture, Go,
event-driven microservices, Terraform IaC, and CI/CD — see `CLAUDE.md` for
full architecture and phase plan.

## Status

Phase 1 (MVP) in progress: generator -> Event Hubs -> Go scoring service ->
Cosmos DB -> dashboard.

## Structure

- `generator/` — Go CLI, synthetic transaction generator with anomaly injection
- `scoring-service/` — Go event-driven scoring microservice
- `dashboard/` — Next.js/TypeScript live dashboard
- `infra/` — Terraform IaC
- `functions/` — Azure Functions (change-feed relay, alert consumer) — Phase 2+
- `ml-service/` — Python/ONNX ML scoring — Phase 4+
- `docs/` — architecture notes, ADRs
