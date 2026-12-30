#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off PYTHONPATH="$base/zs-duckdb4716/lib"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4764/out/qualification.exit || exit 0
test "$(cat studies/4760/out/qualification.exit)" = 0
test "$(cat studies/4764/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duckdb4764.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4758_ROOT="$w/input"
python studies/4752/restore.py "$ZS4758_ROOT" 4758
python studies/4758/recover.py "$ZS4758_ROOT" > "$w/source.json";cmp studies/4758/out/source.json "$w/source.json"
python studies/4759/reference.py "$ZS4758_ROOT" > "$w/reference.json";cmp studies/4759/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4719 4741 4743 4745 4747 4760;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4760/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4764/transform.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4764 '^TestDuckDBValidityConstants4764$' producer_guard235_test.go owner_helpers1467_test.go studies/4764/out
