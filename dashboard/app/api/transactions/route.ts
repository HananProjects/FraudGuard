import { NextResponse } from "next/server";
import { getRecentRows } from "@/lib/store";

export const dynamic = "force-dynamic";

// GET returns the most recent scored transactions, polled by the dashboard
// every couple of seconds in Phase 1. Phase 2 replaces this polling loop
// with Cosmos Change Feed -> Function -> Azure SignalR push updates.
export async function GET() {
  return NextResponse.json({ rows: getRecentRows(100) });
}
