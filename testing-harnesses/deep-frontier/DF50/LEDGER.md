# DF50 ledger

## Pins
- Source: research/next a43758fb (DF49 close, DF49_PARTIAL); engine zeros3.go sha256 prefix 125c8761
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0.
- Run token: b4680ec8b4a57aa6ddd7395d6d3303fd (claimed 2026-12-07T10:25:34Z, lease 45 min)

## Milestones
- 2026-12-07T10:25:34Z claim
- 2026-12-07T10:27:45Z heartbeat (reconciliation: serving-cache inventory, purge sites)
- 2026-12-07T10:34:30Z heartbeat (precise purge draft compiles; tests next)
- 2026-12-07T10:40:39Z checkpoint (precise serving-cache purge at prune/compact/repack, tests)
- 2026-12-07T10:45:30Z checkpoint (exact retirement, tombstone ring, restore case)
- 2026-12-07T10:51:19Z checkpoint (dev lab dev1: precise purge cdc-4k 0.18x, xd-4k 0.44x read CPU)
- 2026-12-07T10:55:01Z D45-I5 reproduced: unstamped mutant reuses 114 stale P entries, plan != cache-off
- 2026-12-07T11:04:13Z checkpoint (D45-I5 source guard: embedded-source token digest; M falls back, plan == cache-off)
- 2026-12-07T11:07:57Z retro: P invalidations by area over DF24-DF50dev (0 pricing-only)
- 2026-12-07T11:28:48Z checkpoint (race/concurrency test, guard fallback test, mutants 13/13 killed in dev2)
- 2026-12-07T11:30:09Z freeze h50 (FROZEN.md, harness) before any h50 run; engine 718cbe0125098ad2
- h50 attempt 1 (raw/h50-attempt1): harness defect, not a rule change: rep JSON was written to a path relative
  to the test's working directory (all reps "FAILED" at the write after measuring; the per-family log lines
  are kept). The R7 step then ran stale_table.sh, which edited the working tree's zeros3.go while regenerating
  the mutant table (restored on exit; verified sha 718cbe01 after). Fixes: absolute output paths in h50.sh;
  stale_table.sh regenerates in a package copy. Rules and families unchanged; all reps rerun.
- 2026-12-07T11:33:21Z h50 attempt 1 harness path defect recorded; harness fixed (rules unchanged), rerun
- 2026-12-07T11:35:11Z h50 PASS R1-R7 (hot read CPU geomean 0.801, p99 0.73-0.79, guard R7)
- 2026-12-07T12:02:58Z checkpoint (authority-generation and presence purge rules after hook finding; mutants 16/16)
