#!/usr/bin/env node
// Reads newline-delimited scored-transaction JSON from stdin (piped from
// `fg-generator | fg-scoring`) and POSTs each row to the dashboard's ingest
// API. Local-dev stand-in for the Event Hubs -> Cosmos Change Feed path
// that Phase 2 wires up for real.
//
// Usage: fg-generator ... | fg-scoring | node scripts/feed.mjs [target-url]

import readline from "node:readline";

const target = process.argv[2] || "http://localhost:3000/api/ingest";
const rl = readline.createInterface({ input: process.stdin });

for await (const line of rl) {
  const trimmed = line.trim();
  if (!trimmed) continue;

  let row;
  try {
    row = JSON.parse(trimmed);
  } catch {
    console.error(`feed: skipping malformed line: ${trimmed}`);
    continue;
  }

  try {
    const res = await fetch(target, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(row),
    });
    if (!res.ok) {
      console.error(`feed: ingest rejected row (${res.status}): ${await res.text()}`);
    }
  } catch (err) {
    console.error(`feed: POST failed: ${err.message}`);
  }
}
