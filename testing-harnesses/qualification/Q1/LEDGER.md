# Q1 ledger

Status words: FIXED (changed and shown with regression evidence), ALREADY_FIXED, ADAPTED (fixed differently from the
proposal), NO_CHANGE (investigated, evidence says leave it), DEFER (out of Q1 scope, handed off), HANDOFF (open defect).
F11 rows are the audit findings on `audit/df-f7-f14` (read only, `testing-harnesses/audits/F11/`).

| Id | Source | Item | Status | Evidence |
|---|---|---|---|---|
| L-01 | DF29-31 | DF30 `qualify.sh` partition receipts: a failed partition is never retried (A), a `.done` file is not bound to a binary (B), and a process orphaned by a killed run writes `.done` into the next run, which then reports "total: 0 pass" for a binary it never ran (C) | FIXED (t1run replaces it; DF30 script kept as history) | `repro/df30_receipts.sh`, `raw/df30_receipts_repro.txt` (A/B/C on the old script, A'/B'/C' refused by t1run); `harness/t1run/q1_test.go` TestStaleReceiptsAreNeverReused, TestKilledRunnerOrphansAreSweptOnly, TestInterruptAndResume |
| L-02 | Q1 | `validate.sh` stamp cache reused a passing t1 stage after a ZEROS3_* env change or a new untracked fixture | FIXED (fingerprint: Go version, relevant env, tracked + unignored files; t1 stages never stamp-cached; atomic stamps) | `repro/stage_cache.sh`, `raw/stage_cache_repro.txt` (old 1/1/1, new 1/0/0) |
| L-03 | Q1 (found by L-08 seeds) | Engine defect: `xdParseHeader` compared uint64 sizes after an int64 conversion; values >= 2^63 passed the bound, and `xdLZRCRecode` then accepted an op outside its base or panicked | FIXED in `zeros3.go` (line-neutral; format and API unchanged) | `zeros3_q1_xdheader_test.go` (four wrapped fields; fails on the pre-fix engine), seed `testdata/fuzz/FuzzXDeltaEnvelope/1a2e3e2bdea2f253`, `raw/fuzz_seed_compare.txt` |
| L-04 | F11-001 / P1 | `costs-normal.json` stale: longest tests started late, `fast` lane slow | FIXED (interim refresh, then the final run's costs) | `z4/t1/costs-normal.meta.json`; `raw/fast_lane.txt` (86 s cold, 3 s warm) |
| L-05 | F11-001 / P2 | Unknown costs silently widen `-fast` | ADAPTED: `-max-unknown` (default 10 %) refuses; unknown tests scheduled as 4 s | `q1_test.go` TestRecordsAndCostsFailClosed |
| L-06 | F11-002 / P3 | gofmt of `zeros3_fb12_records_test.go` | ALREADY_FIXED on `research/next` | `gofmt -l . testing-harnesses` empty (`raw/static_gates.txt`) |
| L-07 | F11-004 / P4 | `b8bench` tag lane did not compile | FIXED (`cmp.Or`) | `raw/vet_tags_before.txt`, `raw/vet_tags_after.txt` |
| L-08 | F11-006 / P5 | Short FuzzXDeltaEnvelope windows did not reach current envelope modes | FIXED: small classic + DF25 residual seeds (P5) and a DF29 LZRC v4 seed (Q1); guided discovery 2-2.6x; a residual-bound mutant still survives 45 s (IDEAS) | `raw/fuzz_seed_compare.txt` |
| L-09 | F11-008, F11-009 / P6 | FB08 improvement bound and DF27 drain cap fail or flake under `-race` | ADAPTED: `testRace` const; FB08 under race asserts the selection does not inflate or stall the transfer; DF27 cap 10x only under race; normal bounds unchanged | `raw/p6_fb08_df27.txt` (normal + race pass; mutants M1, M3 killed) |
| L-10 | F11-003 | Receipts could not show a test that stopped running; skips accepted by regexp | FIXED: exact `z4/t1/skip-policy.tsv` (243 rules), baseline compare + acknowledgements, per-test `summary.tsv`, distinct statuses | `q1_test.go` TestStrictSkipPolicy, TestStrictBaselineAndAcks, TestSummaryIsABaseline, TestStatusesAreDistinct |
| L-11 | Q1 | Runner identity missed the production binary, variables the sources read, exec'd tools, Go version; skip/fail/timeout/infra collapsed; ambient AWS_* reached tests; costs written non-atomically | FIXED (t1run-v3) | `q1_test.go` (14 tests), `negative_test.go`; `raw/runner_ab/summary.txt` (no wall cost) |
| L-12 | Q1 baseline | TestBulkReplicate_ThroughStandardReverseProxy flaky under load (also on `main` 2ac9cab and DF30 3e947b1); fails closed | HANDOFF | `raw/bulk_proxy_flake.txt` |
| L-13 | F11-005 | Plan-cache exclusion from store-size assertions | DEFER (engine-test design; F11 proposes an added whole-store assertion) | F11 `raw/plancache_exclusion.txt` |
| L-14 | F11-007 | Package-level seams not restored via `t.Cleanup` (185 sites) | DEFER (no failure observed; unbounded rewrite) | `IDEAS.md` |
| L-15 | Q1 | FB08 chooser mutant M2 (time-budget term ignored) survives: pre-existing coverage gap | DEFER | `raw/p6_fb08_df27.txt`, `IDEAS.md` |
| L-16 | Q1 | `df15framing` tag lane does not compile (needs DF15/framing.patch, which no longer applies) | DEFER | `raw/vet_tags_after.txt` |
| L-17 | F11 rows 5-6 | Test cost: shard or tier B10/B8 crash matrices | NO_CHANGE: on 4 vCPU the suite is CPU-bound; B10 CPU is engine reconstruction (the code under test) | `raw/test_cost.txt` |
| L-18 | F11-010..012 | DF21 baseline repairs, DF25/26 assertion changes, DF22 resume count | DISPROVEN by F11; nothing to do | F11 `FINDINGS.tsv` |
| L-19 | F12, F13, F14 | Engine cost/handle findings (F12), comparative claims (F13), remote collect safety (F14-001 integrated at 8915546 in DF28) | DEFER: engine and product scope, not qualification infrastructure | audit branch `testing-harnesses/audits/F12..F14/` |
| L-20 | Q1 final run | TestFB08NativeWireSelection failed once under mixed suite load: the wall-clock compression probe turned 3 of 8 records raw (297144 B vs bound 262834); pre-existing (DF30 binary shows the same near-threshold tail), not reproduced in 145 isolated/loaded runs | HANDOFF (acknowledged as prior-failure in the resumed qualification) | `raw/fb08_load_flake.txt`, `raw/qual-run1/`, `raw/qual/acks.tsv` |
