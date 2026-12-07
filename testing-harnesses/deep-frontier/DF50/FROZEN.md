# DF50 frozen confirmation h50 (written before any h50 run)

Candidate: the DF50 engine at the freeze commit (precise serving-cache purge D50-D1, source guard D50-D2).
Control: the same binary with `servingPurgeWholesale` set (the DF49 purge at every purge point; it is
`purgeReadCaches`, unchanged). Both arms run in one process on separate, identically built stores; arms
alternate order every cycle. Dev families (`raw/phaseB/dev1.json`, seeds 4300-4405, 80000-90049) are not reused.

## Families (fresh seeds 93000+; code/zeros3_df50h_test.go.txt)
- H1 cdc-mixed: 64 hot objects, 16-768 KiB random; reads 70% 4 KiB ranges, 30% whole.
- H2 xd-text: 6 text documents (b5Text 700 KiB) + one mutated revision each, authority-migrated (XD deltas);
  reads of the revisions, 60% 4 KiB ranges, 40% 64 KiB ranges.
- H3 scan (neutral control): 400 objects of 32 KiB, each cycle reads 200 distinct objects round-robin.
- H4 large: 3 incompressible 6 MiB objects, 1 MiB ranges.
Each cycle: overwrite 4 of 40 cold 24 KiB keys, `maintPruneHistory(0)` (one purge point), then 200 SigV4
GETs over local HTTP (httptest loopback, 2 clients). 14 cycles per rep, 3 reps. Local signed HTTP, not WAN.

## Metrics
Read-phase process CPU (user+sys, client and server in one process), per-request latency (p50/p95/p99),
TotalAlloc during reads, prune+purge CPU, cache counters, final cache bytes, purge counters.

## Rules (all must hold; ratios are candidate/control summed over reps)
- R1 exactness: every GET byte-exact and status-exact; the dead-entry oracle (no cached chunk or manifest
  outside a fresh full scan's live set) holds after every rep in both arms; Verify(deep) clean at the end.
- R2 hot families H1, H2, H4: read CPU geomean <= 0.85 and each <= 0.95.
- R3 hot families: p99 latency ratio each <= 1.00 (pooled requests of all reps).
- R4 neutral H3: read CPU ratio <= 1.05, or absolute difference <= 30 ms per rep.
- R5 purge cost: median prune+purge CPU per cycle, candidate <= control + 2 ms (each family).
- R6 memory: final serving-cache bytes <= their budgets in both arms; read TotalAlloc ratio <= 1.05 each family.
- R7 source guard (code/stale_table.sh on a fresh corpus, DF50_SEED=9400): the edited, unregenerated build M
  reuses 0 P entries and plans exactly as its cache-off run; the same-source rebuild A2 reuses every P entry A
  wrote and plans exactly as cache-off; the regenerated mutant MR misses P and plans exactly as cache-off.
A failed rule is reported as failed; no rule changes after the first h50 run.
