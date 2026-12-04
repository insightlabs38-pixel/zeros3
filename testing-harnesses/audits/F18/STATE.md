# F18 state

- Batch: F18 Unexplored frontier discovery and experimental validation
- State: **active** (claimed 2026-12-04T02:35Z)
- Run token: d9d13c0dbb516f65bd0705e147b37552
- Lease-until: 2026-12-04T03:20:00Z (45 min, renewed at checkpoints)
- Audit branch tip at claim: 16e46e8 (F17 close: LIMITED)
- Predecessor: F17 closed LIMITED at 16e46e8 (terminal close verified on remote)
- Primary source pin: 48f26a3 (DF31 close, DF31_EFFECTIVE); tested engine ce93ff3 (no .go/go.mod change between them)
- Development state at claim: research/next ca15d64 (Q1 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F17 closed. Coordinator assignment: F18 only,
  no successor; owner away.

## Next step
Profile the engine's cold optimize on the dev workload (raw/prof-dev-default.pprof), decompose its CPU, then build
the one-pass planner prototype (track A) and write RECONCILIATION.md.

## Progress
- 2026-12-04T02:35Z: claim.
- 02:39Z: adaptive start read F14 synthesis, F15-F17 README/DECISIONS/IDEAS, DF28-DF31 reports. Largest open system
  gap: cold whole-store optimize CPU, ~100x restic's backup CPU (DF28 handoff 1), untouched by DF29-DF31 and F15-F17.
  Holdout selection frozen in HOLDOUT.md before any holdout fetch. Dev workload fetched (code/fetch_f18.py dev):
  154,827,073 B, 2,502 objects (raw/manifest-dev.tsv).
- 02:41Z: engine built from 48f26a3 (zeros3.go sha256 ee47a34d..., = DF31's tested engine) with Go 1.27.0, which the
  go command downloaded itself (root go.mod; fresh container). Research binary zeros3-prof adds only a CPU-profile hook
  (code/zeros3_f18prof.go + one `defer` line in main; tooling, not a candidate).
- 02:42Z: dev ingest (in-process PutObject path): 1.34 CPU-s, store 150.5 MB (raw/ingest.jsonl).

## Decisions made while the owner was away
- Primary baseline 48f26a3 (DF31 close), newest closed development batch; Q1 (research/next ca15d64) changes only
  the t1run test runner, no engine source, so 48f26a3 is also the latest engine.
- Principal track chosen: work-efficient exact representation selection (cold optimize CPU vs stored bytes), because
  it is the largest measured system gap no batch has attacked at the algorithm level (RECONCILIATION.md).
