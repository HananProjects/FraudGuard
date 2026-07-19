import { HubConnection, HubConnectionBuilder, LogLevel } from "@microsoft/signalr";

// Azure Functions' SignalR negotiate binding (Serverless mode) returns the
// client's real connection URL + a scoped access token - this is a
// different shape than ASP.NET Core SignalR's built-in negotiate protocol,
// so the SignalR JS client can't auto-negotiate against it; we call it
// ourselves first, matching Microsoft's documented Functions+SignalR pattern.
type NegotiateResponse = {
  url: string;
  accessToken: string;
};

export async function connectSignalR(negotiateUrl: string): Promise<HubConnection> {
  const res = await fetch(negotiateUrl, { method: "POST" });
  if (!res.ok) {
    throw new Error(`negotiate failed: HTTP ${res.status}`);
  }
  const { url, accessToken } = (await res.json()) as NegotiateResponse;

  const connection = new HubConnectionBuilder()
    .withUrl(url, { accessTokenFactory: () => accessToken })
    .withAutomaticReconnect()
    .configureLogging(LogLevel.Warning)
    .build();

  await connection.start();
  return connection;
}
