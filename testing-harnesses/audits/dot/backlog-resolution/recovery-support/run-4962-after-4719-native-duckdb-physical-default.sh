#!/usr/bin/env bash
set -euo pipefail
# Reuse exact original DF235 baseline and independent #974 parent.
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE="${GOCACHE:-/tmp/zs-resume/cache}" TMPDIR="${TMPDIR:-/tmp}" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4962/out/qualification.exit || exit 0
test "$(cat studies/4719/out/qualification.exit)" = 0
test "$(cat studies/4960/out/qualification.exit)" = 0
test "$(cat studies/4960/out/policy-decision.txt)" = hold
test "$(cat studies/4962/out/preflight.exit)" = 0
owner="${ZS_DF235_SOURCE:-/tmp/zs-base235/zeros3.go}"
test "$(git hash-object "$owner")" = 1baf52aba7b0f17a40d9b176629462465becff13
w=$(mktemp -d "$TMPDIR/duckdb4962.XXXXXX");trap 'rm -rf "$w"' EXIT
cp "$owner" "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4719/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = 03fa4ed19b3091e68ad712a987f4ef212ff2b52f
export ZS4717_ROOT="$w/input"
python studies/4717/restore.py "$ZS4717_ROOT"
python studies/4731/reference.py "$ZS4717_ROOT" > "$w/reference.json";cmp studies/4731/out/reference.json "$w/reference.json"
python studies/4962/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" 03fa4ed19b3091e68ad712a987f4ef212ff2b52f studies/4962 '^TestDuckDBCheckpoint(Tree|Reader)4962$' producer_guard235_test.go owner_helpers1467_test.go studies/4962/out
