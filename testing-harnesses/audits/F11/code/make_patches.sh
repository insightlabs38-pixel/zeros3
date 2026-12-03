#!/bin/bash
# make_patches.sh PB OUT: write one unified diff per candidate patch from a worktree PB (detached at e8e86c5 with the
# F11 edits applied) into OUT, each with a short preamble that git apply skips.
set -euo pipefail
PB=$1; OUT=$2
cd "$PB"; BASE=$(git rev-parse HEAD)
git add -N zeros3_race_on_test.go zeros3_race_off_test.go 2>/dev/null || true
mk() { local f=$OUT/$1; shift; local title=$1; shift
  { echo "F11 candidate patch: $title"; echo "Base: $BASE (research/next DF27 close)"; echo "Apply: git apply --check $(basename $f) && git apply $(basename $f)"; echo "Details: patches/MANIFEST.md"; echo
    git diff --no-color --full-index "$BASE" -- "$@"; } > "$f"; }
mk P1-refresh-normal-costs.patch "refresh z4/t1/costs-normal.json from a full t1run -fresh -update-costs run at e8e86c5" testing-harnesses/z4/t1/costs-normal.json
mk P2-t1run-unknown-cost-guard.patch "t1run reports tests without recorded cost and -fast refuses a mostly-unknown selection" testing-harnesses/harness/t1run/main.go testing-harnesses/harness/t1run/negative_test.go
mk P3-gofmt-fb12-records-test.patch "gofmt zeros3_fb12_records_test.go (validate.sh format stage red since cd4225c)" zeros3_fb12_records_test.go
mk P4-b8bench-cmp-or.patch "b8bench tag lane compiles again: use cmp.Or instead of a duplicate cmpOr" zeros3_b8_bench_test.go
mk P5-fuzz-xdelta-small-seeds.patch "FuzzXDeltaEnvelope gets small classic and DF25 residual seeds" zeros3_authority_test.go
mk P6-race-aware-timing.patch "race-build constant; FB08 improvement bound and DF27 drain cap only relaxed under -race" zeros3_race_on_test.go zeros3_race_off_test.go zeros3_fb08_test.go zeros3_df27_test.go
ls -la "$OUT"
