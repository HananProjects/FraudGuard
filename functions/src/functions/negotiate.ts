import { app, input, HttpRequest, HttpResponseInit, InvocationContext } from "@azure/functions";

const HUB_NAME = "fraudguard";

const signalRConnectionInfo = input.generic({
  type: "signalRConnectionInfo",
  name: "connectionInfo",
  hubName: HUB_NAME,
  connectionStringSetting: "AzureSignalRConnectionString",
});

// The dashboard's SignalR client can't connect to Serverless-mode SignalR
// directly - it POSTs here first to get a scoped connection URL + access
// token (this is what "negotiate" means in the SignalR protocol), then
// connects to the URL it gets back.
app.http("negotiate", {
  methods: ["POST", "GET"],
  authLevel: "anonymous",
  route: "negotiate",
  extraInputs: [signalRConnectionInfo],
  handler: async (_request: HttpRequest, context: InvocationContext): Promise<HttpResponseInit> => {
    return { jsonBody: context.extraInputs.get(signalRConnectionInfo) };
  },
});
