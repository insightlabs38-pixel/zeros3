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
Batch 3 (peak heap profile of optimize, CPU profile without the soft limit, knob and hook lanes rerun with the fixed
read-back harness), then per-family lanes (code/run_dev_batch4.sh), pricing experiment (TestF18Price), external
controls, F8-002 recheck, holdout rules frozen, holdout run, write-up, frontier index and queue.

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
- 02:44Z: dev engine lane (profiled binary) finished: optimize 131.4 s wall, 383 CPU-s, maxrss 594 MB; maintenance
  chain to verify -deep OK (raw/engine-dev-prof.jsonl). The optimize report was lost to a parser bug in the lane
  script (CLI prints indented JSON); fixed, lane rerun with the pristine binary for the report.
- 02:48Z: profile decomposition (raw/prof-dev-default.pprof): Go garbage collection is ~2/3 of optimize CPU
  (runtime.gcDrain 226 s cum of 380 s sampled, sweep 34 s more). The engine path (main.main) is 124 s: candidate
  generation 88 s (trial encodes xdEncodeOpsPol 55 s, of it payload compression 45 s; matcher 19 s; index 8 s),
  apply 30 s (re-encode of winners 25 s, warm verify 8 s), solver plus local search 8 s. The CLI sets GOGC=25 and a
  192 MiB soft memory limit for offline maintenance while the process grows to ~600 MB resident.
- 02:53Z: GC matrix (raw/matrix-gc.jsonl; same plan in every lane, 39 changes, planned 41,821,433 B): CLI default
  374 CPU-s / 129 s wall / 598 MB RSS; GOGC=25 without the soft limit 64 CPU-s / 51 s / 729 MB; GOGC=100 without
  limit 54 CPU-s / 50 s / 1,092 MB; GOGC=100 with the limit 330 CPU-s (that lane overlapped a test-binary build;
  rerun queued). Final store 43,782,144 B in every lane but one (43,786,240 B: one 4 KiB block, same plan). CDC-only
  maintenance of the same ingest: 67,457,024 B. Planning is ~1.2 cores once the collector stops thrashing.
- Correction recorded in RECONCILIATION.md: the ~3.4 cores seen in the first run were GC workers.
- 03:02Z: soft-limit matrix (raw/matrix-lim.log, raw/matrix-gc.jsonl): GOGC=25 with limit 384 MiB 339 CPU-s, 512 MiB
  128 CPU-s, 640 MiB 64 CPU-s; GOGC=100 with the 192 MiB limit, clean rerun, 370 CPU-s. Same plan everywhere. The
  thrash is the soft limit below the live heap (gctrace: 17,864 cycles, live heap median 389 MB, max 560 MB).
- 03:04Z: candidate patch F18-001 (patches/F18-001_adaptive_soft_limit.patch): the soft limit follows the live heap
  (never below -max-memory-mib). Dev at CLI defaults: 67.5 CPU-s, 51.8 s, 711 MiB RSS, same plan and final bytes,
  verify OK (raw/matrix-adapt.jsonl).
- 03:12Z: knob and hook lanes, no soft limit (raw/matrix-knobs.jsonl, raw/matrix-hooks.jsonl): -locality 32 keeps the
  bytes (43,786,240 B) at 0.57x CPU; -candidates 1 loses ~37% of the reduction (H-A refuted for the engine's own
  discovery); plan replay (discovery returns the default plan's bases) 20.4 vs 69.7 CPU-s, so search is ~70% of
  planning CPU; newest-anchored same-key chains (nextN) 43,929,600 B vs oldest-anchored (prevN) 50,270,208 B.
- 03:13Z: read-back harness bug found and fixed: newStreamReader is the CDC-only reader and bypasses authority, so
  reads of delta-converted objects failed in the harness. A real HTTP GET (zeros3 serve on loopback, SigV4 curl)
  returned correct SHA-256s for the same objects. TestF18Read now uses headServed + openServedReader (the GET path);
  batch 2 read results are void and rerun in batch 3. Not an engine defect.
- 03:15Z: batch 3 started (code/run_dev_batch3.sh). RSS figures are MiB (maxrss_kb/1024); earlier "MB" for RSS
  means MiB.

## Decisions made while the owner was away
- Primary baseline 48f26a3 (DF31 close), newest closed development batch; Q1 (research/next ca15d64) changes only
  the t1run test runner, no engine source, so 48f26a3 is also the latest engine.
- Principal track chosen: work-efficient exact representation selection (cold optimize CPU vs stored bytes), because
  it is the largest measured system gap no batch has attacked at the algorithm level (RECONCILIATION.md).
