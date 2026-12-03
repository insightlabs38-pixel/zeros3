#!/usr/bin/env python3
# Writes FINDINGS.tsv from the rows below (one place to edit).
import sys
H = ["id", "status", "severity", "source_sha", "invariant", "evidence", "proposed_action", "df_destination"]
R = [
 ["F11-001", "CONFIRMED", "MEDIUM", "e8e86c5",
  "scripts/validate.sh fast runs only root tests recorded at <=1 s (documented ~30-60 s)",
  "raw/fast_lane.txt; raw/t1_summary.txt (fast lane section)",
  "patches/P1 (refreshed costs-normal.json) + P2 (t1run counts unknown costs, -fast refuses >10% unknown); refresh costs at every DF close from a full t1run",
  "next DF batch (harness only)"],
 ["F11-002", "CONFIRMED", "MEDIUM", "e8e86c5",
  "the repository's own format gate passes on the qualified head (validate.sh fast/format, qualify step gofmt)",
  "raw/gates_at_head.txt",
  "patches/P3 (gofmt zeros3_fb12_records_test.go); receipts state the gofmt scope and toolchain",
  "next DF batch"],
 ["F11-003", "CONFIRMED", "MEDIUM", "e8e86c5",
  "DF qualification is reproducible from committed tooling and its receipts can show a test that stopped running",
  "raw/gates_at_head.txt; raw/status_drift_df20_df21_e8e86c5.txt; raw/t1_summary.txt (skips section)",
  "qualify DF batches with t1run (-allow-skip from a committed env-gated-lane list) and commit its evidence JSON; diff the per-test status set against the previous batch; list qualify.sh steps not run as open",
  "next DF batch (process)"],
 ["F11-004", "CONFIRMED", "LOW", "e8e86c5",
  "every build-tagged test lane still compiles",
  "raw/tag_lanes_vet.txt",
  "patches/P4 (b8bench uses cmp.Or); add go vet -tags per lane to an extended lane",
  "next DF batch"],
 ["F11-005", "CONFIRMED", "LOW", "e8e86c5",
  "excluding the DF24 plan cache from store-size assertions does not remove resource coverage",
  "raw/plancache_exclusion.txt; code/overlays/plancache_exclusion.diff",
  "keep the data-footprint assertion and add one on the whole store directory (or cache <= its budget and a stated share of the store)",
  "DF24 follow-up / next DF"],
 ["F11-006", "CONFIRMED", "LOW", "e8e86c5",
  "the xdelta envelope fuzzer reaches the current wire versions at a useful exec rate",
  "raw/fuzz_seeds.txt",
  "patches/P5 (small and DF25 residual seeds)",
  "next DF batch"],
 ["F11-007", "PROBABLE", "LOW", "e8e86c5",
  "a failing test cannot leave package-level seams set for the tests after it in the same process",
  "raw/seams.tsv (global-assign-unrestored rows)",
  "set seams through a helper that registers t.Cleanup (e.g. testJournalFault, testHook)",
  "opportunistic"],
 ["F11-008", "PROBABLE", "LOW", "e8e86c5",
  "TestDF27OnlineOptimizeChurn bounds drain time as before outside -race",
  "zeros3_df27_test.go:176 (df27Drain) at e8e86c5; DF27/raw/qualification.txt",
  "apply the 10x progress cap only in race builds (build-tagged const)",
  "opportunistic"],
]
w = open(sys.argv[1], "w")
w.write("\t".join(H) + "\n")
for r in R + [l.split("\t") for l in open(sys.argv[2]).read().splitlines() if l.strip()] if len(sys.argv) > 2 else R:
    assert len(r) == len(H), r
    w.write("\t".join(r) + "\n")
