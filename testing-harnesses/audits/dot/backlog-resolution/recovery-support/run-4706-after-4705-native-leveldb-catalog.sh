#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4706/out/qualification.exit || exit 0
test "$(cat studies/4705/out/qualification.exit)" = 0
test "$(cat studies/4706/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/leveldb4706.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4703_ROOT="$w/input"
python studies/4703/restore.py "$ZS4703_ROOT"
python studies/4706/reference.py "$ZS4703_ROOT" >"$w/reference.json";cmp studies/4706/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4705/out/candidate.patch)
blob=$(cat studies/4705/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4706/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4706 '^TestLevelDBLegacy(Log4705|Catalog4706)$' producer_guard235_test.go owner_helpers1467_test.go studies/4706/out
