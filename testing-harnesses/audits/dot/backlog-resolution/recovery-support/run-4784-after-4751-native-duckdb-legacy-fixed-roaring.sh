#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off PYTHONPATH="$base/zs-duckdb4716/lib"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4784/out/qualification.exit || exit 0
test "$(cat studies/4751/out/qualification.exit)" = 0
test "$(cat studies/4784/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duckdb4784.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4773_ROOT="$w/key" ZS4761_ROOT="$w/roaring" ZS4758_ROOT="$w/constant"
python studies/4752/restore.py "$ZS4773_ROOT" 4773;python studies/4752/restore.py "$ZS4761_ROOT" 4761;python studies/4752/restore.py "$ZS4758_ROOT" 4758
python studies/4762/reference.py "$ZS4761_ROOT" 4761 > "$w/roaring.json";cmp studies/4762/out/reference.json "$w/roaring.json"
python studies/4762/reference.py "$ZS4758_ROOT" 4758 > "$w/constant.json";cmp studies/4762/out/constant.json "$w/constant.json"
python studies/4783/reference.py "$ZS4773_ROOT" > "$w/reference.json";cmp studies/4783/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4719 4741 4743 4745 4747 4749 4751;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4751/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4784/transform.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4784 '^TestDuckDBLegacyRoaringFixed4784$' producer_guard235_test.go owner_helpers1467_test.go studies/4784/out
