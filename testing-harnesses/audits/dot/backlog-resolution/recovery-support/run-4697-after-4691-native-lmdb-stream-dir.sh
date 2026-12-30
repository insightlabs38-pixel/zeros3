#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4697/out/qualification.exit || exit 0
test "$(cat studies/4691/out/qualification.exit)" = 0
test "$(cat studies/4697/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/lmdb4697.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4689_BASE="$w/input"
python studies/4689/restore.py "$ZS4689_BASE" >"$w/restore.txt";cmp studies/4689/out/restore.txt "$w/restore.txt"
python studies/4686/acquire.py "$base/zs-lmdb4686" >"$w/tool.txt";cmp studies/4686/out/acquire.txt "$w/tool.txt"
mkdir -p "$w/large";PYTHONPATH="$base/zs-lmdb4686/1.7.5" python studies/4696/producer.py "$w/large" >"$w/large.json";cmp studies/4696/out/source.json "$w/large.json";export ZS4696_FILE="$w/large/source/data.mdb"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4691/out/candidate.patch)
blob=$(cat studies/4691/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4697/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4697 '^TestLMDB09(StreamDirectory4697|ReceiptOrder4697|Large4696)$' producer_guard235_test.go owner_helpers1467_test.go studies/4697/out
