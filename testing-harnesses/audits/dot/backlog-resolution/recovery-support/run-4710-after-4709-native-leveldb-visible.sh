#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4710/out/qualification.exit || exit 0
test "$(cat studies/4709/out/qualification.exit)" = 0
test "$(cat studies/4710/out/syntax.exit)" = 0
w=$(mktemp -d "$TMPDIR/leveldb4710.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4703_ROOT="$w/input" ZS4707_ROOT="$w/compressed"
python studies/4703/restore.py "$ZS4703_ROOT";python studies/4707/restore.py "$ZS4707_ROOT"
python studies/4702/acquire.py "$base/zs-leveldb4702" >"$w/acquire.json";cmp studies/4702/out/acquire.json "$w/acquire.json"
mkdir -p "$w/replay-plain" "$w/replay-compressed";python studies/4703/restore.py "$w/replay-plain";python studies/4707/restore.py "$w/replay-compressed"
PYTHONPATH="$base/zs-leveldb4702/lib" python studies/4710/reference.py "$w/replay-plain" "$w/replay-compressed" >"$w/reference.json";cmp studies/4710/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4705/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4706/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4709/out/candidate.patch)
blob=$(cat studies/4709/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4710/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4710 '^TestLevelDBLegacy(Log4705|Catalog4706|ManifestState4709|Visible4710)$' producer_guard235_test.go owner_helpers1467_test.go studies/4710/out
