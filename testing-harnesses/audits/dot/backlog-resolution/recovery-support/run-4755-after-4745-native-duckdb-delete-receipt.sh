#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off PYTHONPATH="$base/zs-duckdb4716/lib"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4755/out/qualification.exit || exit 0
test "$(cat studies/4745/out/qualification.exit)" = 0
test "$(cat studies/4755/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duckdb4755.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4717_ROOT="$w/ordinary" ZS4752_ROOT="$w/controls" ZS4754_ROOT="$w/new" ZS4756_ROOT="$w/dense"
python studies/4717/restore.py "$ZS4717_ROOT";python studies/4752/restore.py "$ZS4752_ROOT" 4752;python studies/4752/restore.py "$ZS4754_ROOT" 4754;python studies/4752/restore.py "$ZS4756_ROOT" 4756
python studies/4753/reference.py "$ZS4717_ROOT" "$ZS4752_ROOT" > "$w/delete.json";cmp studies/4753/out/reference.json "$w/delete.json"
python studies/4754/reference.py "$ZS4754_ROOT" > "$w/new.json";cmp studies/4754/out/reference.json "$w/new.json"
python studies/4756/reference.py "$ZS4756_ROOT" > "$w/dense.json";cmp studies/4756/out/reference.json "$w/dense.json"
python studies/4755/reference.py > "$w/reference.json";cmp studies/4755/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4719 4741 4743 4745;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4745/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4755/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4755 '^TestDuckDBDeleteReceipt4755$' producer_guard235_test.go owner_helpers1467_test.go studies/4755/out
