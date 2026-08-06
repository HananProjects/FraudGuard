# Precision/recall evaluation

Turns the manual, one-off Phase 1 measurement into a repeatable benchmark.
Pipes the generator's labeled synthetic traffic through the scoring service
and scores every prediction against the `injectedAnomaly` ground-truth label
that's already in each output row — no separate label file needed.

```sh
cd generator && go build -o /tmp/fg-generator .
cd scoring-service && go build -o /tmp/fg-scoring .

/tmp/fg-generator -mode=random -rate=10 -count=1500 -accounts=200 -seed=99 -sink=stdout 2>/dev/null \
  | /tmp/fg-scoring 2>/dev/null \
  | python3 eval/precision_recall.py
```

Reports precision/recall/F1 at both the HIGH-only threshold and the
MEDIUM+HIGH threshold (the one the original Phase 1 number used), plus a
per-anomaly-pattern recall breakdown (amount outlier / velocity burst /
impossible travel) so a regression in one specific check doesn't hide inside
an aggregate number.

**Methodology note:** `-seed=99 -rate=10 -count=1500 -accounts=200` reproduces
the exact conditions the documented baseline was measured under (see
`CLAUDE.md`'s "Rules-engine baseline" section) — use it for before/after
comparisons. Don't tune thresholds against this seed directly; explore on a
different seed (e.g. `-seed=1`) and only validate the final choice here, or
the reported number just measures how well you fit one specific random
stream, not real generalization. `-count=1500` at `-rate=10` takes ~150s
wall-clock (the generator paces in real time) — use a smaller `-count` for
fast exploration iterations, the full count only for a number worth reporting.
