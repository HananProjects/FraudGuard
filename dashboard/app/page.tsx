"use client";

import { useEffect, useState } from "react";
import type { ScoredTransaction } from "@/lib/store";
import { connectSignalR } from "@/lib/signalr";
import type { HubConnection } from "@microsoft/signalr";

const POLL_INTERVAL_MS = 2000;
const MAX_ROWS = 500;

// Set once the dashboard is deployed against real Azure infra (points at
// the Function App's /api/negotiate route). Unset locally, where the
// generator/scoring-service pipeline feeds scripts/feed.mjs -> /api/ingest
// instead - see the polling fallback below.
const NEGOTIATE_URL = process.env.NEXT_PUBLIC_NEGOTIATE_URL;

const RISK_STYLES: Record<ScoredTransaction["riskLevel"], string> = {
  low: "bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300",
  medium: "bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300",
  high: "bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-300",
};

function RiskBadge({ level }: { level: ScoredTransaction["riskLevel"] }) {
  return (
    <span
      className={`inline-block rounded-full px-2.5 py-0.5 text-xs font-semibold uppercase tracking-wide ${RISK_STYLES[level]}`}
    >
      {level}
    </span>
  );
}

// Shape of a message relayed from the Cosmos change feed via the Azure
// Function (see functions/src/functions/changeFeedToSignalR.ts) - this is
// scoring-service's cosmosDocument shape, not the local /api/transactions
// polling shape, so it's normalized into ScoredTransaction on arrival.
type ChangeFeedMessage = {
  id: string;
  accountId: string;
  amount: number;
  riskScore: number;
  riskLevel: ScoredTransaction["riskLevel"];
  reasons?: string[];
  timestamp: string;
  injectedAnomaly?: string;
};

function normalize(msg: ChangeFeedMessage): ScoredTransaction {
  return {
    transactionId: msg.id,
    accountId: msg.accountId,
    amount: msg.amount,
    riskScore: msg.riskScore,
    riskLevel: msg.riskLevel,
    reasons: msg.reasons ?? [],
    injectedAnomaly: msg.injectedAnomaly,
    receivedAt: msg.timestamp,
  };
}

export default function Home() {
  const [rows, setRows] = useState<ScoredTransaction[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [live, setLive] = useState(false);

  useEffect(() => {
    let cancelled = false;

    if (!NEGOTIATE_URL) {
      // Local dev fallback: no Azure deployed yet, poll the in-memory API
      // route fed by `generator | scoring-service | scripts/feed.mjs`.
      async function poll() {
        try {
          const res = await fetch("/api/transactions", { cache: "no-store" });
          if (!res.ok) throw new Error(`HTTP ${res.status}`);
          const data = await res.json();
          if (!cancelled) {
            setRows(data.rows ?? []);
            setError(null);
          }
        } catch (err) {
          if (!cancelled) {
            setError(err instanceof Error ? err.message : "failed to fetch transactions");
          }
        }
      }
      poll();
      const id = setInterval(poll, POLL_INTERVAL_MS);
      return () => {
        cancelled = true;
        clearInterval(id);
      };
    }

    // Real-time path: connect to Azure SignalR via the Function App's
    // negotiate endpoint, then append each relayed scored transaction.
    let connection: HubConnection | undefined;

    connectSignalR(NEGOTIATE_URL)
      .then((conn) => {
        if (cancelled) {
          conn.stop();
          return;
        }
        connection = conn;
        setLive(true);
        setError(null);

        conn.on("transactionScored", (msg: ChangeFeedMessage) => {
          setRows((prev) => [normalize(msg), ...prev].slice(0, MAX_ROWS));
        });
        conn.onreconnecting(() => setLive(false));
        conn.onreconnected(() => setLive(true));
        conn.onclose(() => setLive(false));
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "failed to connect to SignalR");
        }
      });

    return () => {
      cancelled = true;
      connection?.stop();
    };
  }, []);

  const counts = rows.reduce(
    (acc, r) => {
      acc[r.riskLevel]++;
      return acc;
    },
    { low: 0, medium: 0, high: 0 } as Record<ScoredTransaction["riskLevel"], number>,
  );

  return (
    <div className="flex flex-1 flex-col bg-zinc-50 font-sans dark:bg-black">
      <main className="mx-auto flex w-full max-w-4xl flex-1 flex-col gap-6 px-6 py-10">
        <header className="flex flex-col gap-1">
          <h1 className="text-2xl font-semibold tracking-tight text-black dark:text-zinc-50">
            FraudGuard
          </h1>
          <p className="text-sm text-zinc-600 dark:text-zinc-400">
            {NEGOTIATE_URL
              ? `Live-scored transaction feed via Azure SignalR${live ? "" : " (connecting...)"}.`
              : `Live-scored transaction feed, polling every ${POLL_INTERVAL_MS / 1000}s.`}
          </p>
        </header>

        <div className="flex gap-4 text-sm">
          <span className="rounded-md bg-white px-3 py-1.5 shadow-sm ring-1 ring-zinc-200 dark:bg-zinc-900 dark:ring-zinc-800">
            Low: <strong>{counts.low}</strong>
          </span>
          <span className="rounded-md bg-white px-3 py-1.5 shadow-sm ring-1 ring-zinc-200 dark:bg-zinc-900 dark:ring-zinc-800">
            Medium: <strong>{counts.medium}</strong>
          </span>
          <span className="rounded-md bg-white px-3 py-1.5 shadow-sm ring-1 ring-zinc-200 dark:bg-zinc-900 dark:ring-zinc-800">
            High: <strong>{counts.high}</strong>
          </span>
        </div>

        {error && (
          <p className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-950/40 dark:text-red-300">
            {error}
          </p>
        )}

        <div className="overflow-hidden rounded-lg bg-white shadow-sm ring-1 ring-zinc-200 dark:bg-zinc-900 dark:ring-zinc-800">
          <table className="w-full text-left text-sm">
            <thead className="bg-zinc-50 text-xs uppercase text-zinc-500 dark:bg-zinc-950 dark:text-zinc-400">
              <tr>
                <th className="px-4 py-2 font-medium">Account</th>
                <th className="px-4 py-2 font-medium">Amount</th>
                <th className="px-4 py-2 font-medium">Risk</th>
                <th className="px-4 py-2 font-medium">Score</th>
                <th className="px-4 py-2 font-medium">Reasons</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-zinc-100 dark:divide-zinc-800">
              {rows.length === 0 && (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-zinc-500 dark:text-zinc-400">
                    No transactions yet - run the generator/scoring-service pipeline into scripts/feed.mjs.
                  </td>
                </tr>
              )}
              {rows.map((row) => (
                <tr key={row.transactionId}>
                  <td className="px-4 py-2 font-mono text-xs text-zinc-700 dark:text-zinc-300">
                    {row.accountId}
                  </td>
                  <td className="px-4 py-2 text-zinc-900 dark:text-zinc-100">
                    ${row.amount.toFixed(2)}
                  </td>
                  <td className="px-4 py-2">
                    <RiskBadge level={row.riskLevel} />
                  </td>
                  <td className="px-4 py-2 text-zinc-700 dark:text-zinc-300">
                    {row.riskScore.toFixed(0)}
                  </td>
                  <td className="px-4 py-2 text-xs text-zinc-500 dark:text-zinc-400">
                    {row.reasons.length > 0 ? row.reasons.join("; ") : "—"}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </main>
    </div>
  );
}
