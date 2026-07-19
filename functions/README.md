# functions

Azure Functions (Node/TypeScript, v4 programming model) relaying Cosmos DB's
change feed to Azure SignalR, plus the SignalR negotiate endpoint the
dashboard client calls.

- `src/functions/changeFeedToSignalR.ts` — Cosmos DB trigger on the
  `transactions` container, broadcasts every scored transaction to all
  connected SignalR clients as a `transactionScored` message.
- `src/functions/negotiate.ts` — HTTP endpoint (`/api/negotiate`) the
  dashboard's `@microsoft/signalr` client calls to get a connection
  URL/token, per Azure's Functions+SignalR pattern (not ASP.NET Core's
  built-in auto-negotiate, which assumes a different endpoint shape).

## Local development

Requires the [Azure Functions Core Tools](https://learn.microsoft.com/azure/azure-functions/functions-run-local)
(`func`) and the Azurite storage emulator, neither of which are set up in
this repo yet (no Azure resources have been provisioned). To try it locally
once you do:

```
cp local.settings.json.example local.settings.json
# fill in CosmosDBConnection / AzureSignalRConnectionString from your deployed resources
npm install
npm start   # runs `tsc` then `func start`
```

## Deploy

Handled by `.github/workflows/deploy.yml` (`Azure/functions-action`), after
Terraform creates the Function App resource this code deploys into — see
root `CLAUDE.md` and `infra/README.md`.
