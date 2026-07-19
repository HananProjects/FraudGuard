import { NextRequest, NextResponse } from "next/server";
import { addRow, RiskLevel, ScoredTransaction } from "@/lib/store";

export const dynamic = "force-dynamic";

const RISK_LEVELS: RiskLevel[] = ["low", "medium", "high"];

function isValidRow(body: unknown): body is Omit<ScoredTransaction, "receivedAt"> {
  if (typeof body !== "object" || body === null) return false;
  const b = body as Record<string, unknown>;
  return (
    typeof b.transactionId === "string" &&
    typeof b.accountId === "string" &&
    typeof b.amount === "number" &&
    typeof b.riskScore === "number" &&
    typeof b.riskLevel === "string" &&
    RISK_LEVELS.includes(b.riskLevel as RiskLevel) &&
    // Go's nil []string marshals as JSON null (not omitted/[]), which
    // scoring-service emits whenever a transaction has no flagged reasons.
    (b.reasons === undefined || b.reasons === null || Array.isArray(b.reasons))
  );
}

// POST receives one scored transaction (as emitted by scoring-service on
// stdout, relayed here by scripts/feed.mjs) and appends it to the in-memory
// store the dashboard polls.
export async function POST(req: NextRequest) {
  let body: unknown;
  try {
    body = await req.json();
  } catch {
    return NextResponse.json({ error: "invalid JSON body" }, { status: 400 });
  }

  if (!isValidRow(body)) {
    return NextResponse.json({ error: "malformed scored-transaction payload" }, { status: 400 });
  }

  addRow({
    transactionId: body.transactionId,
    accountId: body.accountId,
    amount: body.amount,
    riskScore: body.riskScore,
    riskLevel: body.riskLevel,
    reasons: body.reasons ?? [],
    injectedAnomaly: body.injectedAnomaly,
    receivedAt: new Date().toISOString(),
  });

  return NextResponse.json({ ok: true });
}
