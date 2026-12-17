# DF50 ledger

## Pins
- Source: research/next a43758fb (DF49 close, DF49_PARTIAL); engine zeros3.go sha256 prefix 125c8761
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0.
- Run token: b4680ec8b4a57aa6ddd7395d6d3303fd (claimed 2026-12-07T10:25:34Z, lease 45 min)

## Reconciliation (at claim)
- DF49 close a43758fb DF49_PARTIAL: live graph adopted; open D49-I1 (authority stores), D49-I3 (rotation,
  owner decision). DF48 README/LEDGER (plain memo) are authoritative over the DF45-48 HANDOFF row (compact memo
  rejected); DF46's unrestricted cold-carry figure is not a baseline (DF47 repair). Carried DF50 inputs:
  D48-I3 (wholesale purge on prune), D45-I7 (deleted-content plan entries), D45-I5 (stale table), D45-I1 (prices
  in P). Highest-cost mechanism found: the per-prune wholesale purge of content-keyed serving caches, paid by
  every maintenance pass of a store with retention and overwrites; the suggested P/price factoring did not
  survive reconciliation (0 pricing-only P invalidations in 26 releases).

## Decision ledger
- D50-A1 serving caches are content-keyed; only descriptors are physical (inventory, DESIGN.md).
- D50-A2 prune is the only reference-removal path; restore re-references a retained row's digest.
- D50-A3 the canonical build has no VCS stamp; D45-I5 reproduced (raw/phaseA/stale-incumbent*).
- D50-A4 retrospective: P invalidations by cause (raw/phaseA/areas.txt); pricing-only 0 of 14.
- D50-D1 adopted: precise purge by exact retirement + tags + fences + tombstone ring (h50).
- D50-D1b adopted after the authority lane: authority-generation and presence eviction (h50b).
- D50-D2 adopted: embedded-source token digest gate on the producer table (R7, h50 and h50b).
- D50-R1 rejected in design: survive-one-purge-point age rule for programs (no incumbent bound existed:
  online passes never purged; only prunes did).
- D50-R2 rejected in design: three-window retirement log without a ring (a stalled reader across purge points
  could reinsert a retired digest).
- D50-N1 not built, measured: logical/physical split of P (2-3 of 14) -> DF51; admission-plumbing cut (1 of 14),
  policy-by-value (2-3 of 14) -> DF51; pricing split closed (D50-I4).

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
- h50 (raw/h50, engine 718cbe01): R1-R7 PASS. Hot read CPU geomean 0.801 (H1 0.696, H2 0.831, H4 0.888),
  p99 0.73-0.79, H3 0.917, purge +0.0-0.05 ms, R7 guard PASS.
- Authority lane check after h50: under ZEROS3_G1_RETIRE_ALL, TestDF50ConcurrentPurge found chunk entries of
  live objects whose CDC records the hook had retired onto bodies (live content, changed representation; the
  wholesale arm passes). The same path covers a base body rebased away and reclaimed while the reader's
  manifest stays live (pruned payload). Repair (D50-D1b): entries carry the authority generation their read
  began under; a purge point evicts chunk/program entries of an older generation and chunks no longer stored
  (pack locator or loose file). Tests conditioned on the generation; TestDF50AuthorityAndPresence added.
  Mutants dev3: M1 survived (its only killer used an unstored fake chunk, now evicted by presence); test fixed;
  dev4 16/16 killed (raw/mutants-dev4.txt; dev3 output was not kept).
- 2026-12-07T12:03:41Z freeze h50b (fresh seeds, H5 churn, R8) before any h50b run; engine 30c6e903a0ec6cea
- h50b (raw/h50b, engine 30c6e903, test binary d7be4bcb): R1-R8 PASS. Hot read CPU geomean 0.794 (H1 0.737,
  H2 0.821, H4 0.826), p99 0.76-0.89, H3 0.911, purge +0.04-0.06 ms, alloc 0.75-0.98, R7 PASS.
  R8 is vacuous: H5's AuthorityMigrate published nothing (the authority generation stayed 12; program misses
  equal H2's). Post-holdout dev (raw/postholdout, labeled, not a gate): the generation moved every 4th cycle
  (authInvalidate after the migrate): H5 read CPU 0.874 of wholesale, program misses 126 vs 33 (no churn) vs 427.
- 2026-12-07T12:10:10Z h50b PASS R1-R8 (R8 vacuous, post-holdout churn 0.874); qualification next
- 2026-12-07T12:15:05Z final source (source map renumbered, debug seam removed); fast PASS; root-qualify next
- 2026-12-07T12:25:09Z heartbeat (root-qualify running 1532/2304; handoff draft)
- 2026-12-07T12:27:47Z root-qualify PASS 2304 = 2056 + 248 (test binary 004215cb); costs and baseline refreshed; authority next
- 2026-12-07T12:28:27Z heartbeat (authority lanes running; static/compat scripts)
- 2026-12-07T12:47:40Z heartbeat (authority hook lane running)
- 2026-12-07T12:57:16Z authority PASS (hook 1947+237, native 109+11, no ack), G1 ledger exit 0; targeted race next
- 2026-12-07T13:02:55Z targeted race 100: 99 pass + 1 skip; README draft; static + compat next
- 2026-12-07T13:04:24Z static PASS (reproducible 9de3c918), DF49<->DF50 compat alternation clean
- Duet at close: audit/df-f7-f14 711cd5fd (F23 COMPLETE: remote I/O; F24 active). Nothing on cache lifecycle;
  F23-013 (serve ignores ?versionId on DELETE) is outside DF50's paths; nothing imported.
- Qualification at final source de677b0e (h50b engine 30c6e903 + source-map comments; zeros3_df50_test.go
  5dc7a51f, test binary 004215cb, production binary 5419cfa2):
  fast PASS (raw/fast); root-qualify strict PASS 2304 = 2056 + 248, +9 DF50 tests, none removed, no
  PASS->non-pass (raw/qual, added-removed.txt), costs-normal(.meta).json and baseline-normal.tsv refreshed;
  authority PASS without acknowledgement: hook 1947 + 237, native 109 + 11 (67 reused from the same binary
  identity); G1 ledger exit 0, 314 tests, 36 invariants (raw/authority; a first ledger invocation with a wrong
  argument order was overwritten by the correct run); targeted race 100 selected: 99 pass + 1 env-gated
  benchmark skip (raw/race); static PASS: gofmt, vet, stdlib only (new imports embed, go/scanner, go/token),
  CGO_ENABLED=0 -trimpath build 31.1 MB, reproducible 9de3c918, source maps, identity of 23 commits, 0 trailers
  (raw/static.txt); DF49<->DF50 binaries alternating optimize -apply / optimize / verify -deep on one store: all
  verify clean, 30/30 bodies (raw/compat). Mutants 16/16 (raw/mutants-dev4.txt).
- NOT RUN: fuzz (no parser of untrusted input, no format), SIGKILL (no durable state), full race, multi-hour
  lab, WAN and real cloud (no remote path changed).
- 2026-12-07T13:05:14Z close: DF50_PARTIAL (lease released)
