import { app, output, InvocationContext } from "@azure/functions";

// "fraudguard" here is just SignalR's logical hub name for routing - in
// Serverless mode there's no actual hub server process to match it against,
// unlike SignalR's Default mode.
const HUB_NAME = "fraudguard";

const signalROutput = output.generic({
  type: "signalR",
  name: "signalRMessages",
  hubName: HUB_NAME,
  connectionStringSetting: "AzureSignalRConnectionString",
});

// Cosmos DB trigger: fires whenever the transactions container's change feed
// has new/updated documents (i.e. every scored transaction the scoring
// service writes), and relays each one to every connected SignalR client.
// %VAR% syntax pulls database/container names from the same Terraform-set
// app settings the Go scoring-service reads directly (COSMOS_DATABASE etc.),
// so there is one source of truth for these names, not two.
app.cosmosDB("changeFeedToSignalR", {
  connection: "CosmosDBConnection",
  databaseName: "%COSMOS_DATABASE%",
  containerName: "%COSMOS_CONTAINER%",
  leaseContainerName: "%COSMOS_LEASE_CONTAINER%",
  createLeaseContainerIfNotExists: false,
  extraOutputs: [signalROutput],
  handler: async (documents: unknown[], context: InvocationContext) => {
    context.log(`changeFeedToSignalR: relaying ${documents.length} scored transaction(s)`);

    const messages = documents.map((doc) => ({
      target: "transactionScored",
      arguments: [doc],
    }));

    context.extraOutputs.set(signalROutput, messages);
  },
});
