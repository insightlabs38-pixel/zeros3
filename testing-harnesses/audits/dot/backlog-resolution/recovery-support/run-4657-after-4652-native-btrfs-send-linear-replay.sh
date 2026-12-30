#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4657/out/qualification.exit || exit 0
test "$(cat studies/4652/out/qualification.exit)" = 0
test "$(cat studies/4657/out/syntax.exit)" = 0
w=$(mktemp -d "$TMPDIR/btrfs4657.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4650_STREAM="$w/original.stream"
python studies/4650/acquire.py "$ZS4650_STREAM" >"$w/acquire.txt";cmp studies/4650/out/acquire.txt "$w/acquire.txt"
python studies/4655/acquire.py >"$w/demo.txt";cmp studies/4655/out/acquire.txt "$w/demo.txt"
python studies/4656/reference.py studies/4655/fixtures/demo.sendstream >"$w/reference.json";cmp studies/4656/out/result.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4652/out/candidate.patch)
blob=$(cat studies/4652/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4657/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4657 '^TestNativeBtrfsSendLinearReplay4657$' producer_guard235_test.go owner_helpers1467_test.go studies/4657/out
