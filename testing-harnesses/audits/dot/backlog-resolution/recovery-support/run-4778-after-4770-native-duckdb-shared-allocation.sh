#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off PYTHONPATH="$base/zs-duckdb4716/lib"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4778/out/qualification.exit || exit 0
test "$(cat studies/4770/out/qualification.exit)" = 0
test "$(cat studies/4778/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duckdb4778.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4717_ROOT="$w/ordinary" ZS4773_ROOT="$w/sparse"
python studies/4717/restore.py "$ZS4717_ROOT";python studies/4752/restore.py "$ZS4773_ROOT" 4773;python studies/4777/economics.py > "$w/economics.json";cmp studies/4777/out/economics.json "$w/economics.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4719 4770;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4770/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4778/transform.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4778 '^TestDuckDBSharedAllocation4778$' producer_guard235_test.go owner_helpers1467_test.go studies/4778/out
