// In-memory ring buffer of scored transactions, standing in for Cosmos DB
// until Phase 2 wires up the real Change Feed -> SignalR path. Kept on
// globalThis so it survives Next.js dev-server module hot-reloads.

export type RiskLevel = "low" | "medium" | "high";

export type ScoredTransaction = {
  transactionId: string;
  accountId: string;
  amount: number;
  riskScore: number;
  riskLevel: RiskLevel;
  reasons: string[];
  injectedAnomaly?: string;
  receivedAt: string;
};

const MAX_ROWS = 500;

declare global {
  // eslint-disable-next-line no-var
  var __fraudguardRows: ScoredTransaction[] | undefined;
}

function rows(): ScoredTransaction[] {
  if (!globalThis.__fraudguardRows) {
    globalThis.__fraudguardRows = [];
  }
  return globalThis.__fraudguardRows;
}

export function addRow(row: ScoredTransaction) {
  const r = rows();
  r.unshift(row);
  if (r.length > MAX_ROWS) r.length = MAX_ROWS;
}

export function getRecentRows(limit = 100): ScoredTransaction[] {
  return rows().slice(0, limit);
}
