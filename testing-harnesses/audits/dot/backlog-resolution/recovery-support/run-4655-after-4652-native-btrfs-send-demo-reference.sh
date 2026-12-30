#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4655/out/qualification.exit || exit 0
test "$(cat studies/4652/out/qualification.exit)" = 0
test "$(cat studies/4655/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/btrfs4655.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4655/acquire.py >"$w/acquire.txt";cmp studies/4655/out/acquire.txt "$w/acquire.txt"
python studies/4655/reference.py studies/4655/fixtures/demo.sendstream "$base/zs-btrfs4629" >"$w/reference.json";cmp studies/4655/out/result.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4652/out/candidate.patch)
blob=$(cat studies/4652/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4655 '^TestBtrfsSendV1Demo4655$' owner_helpers1467_test.go studies/4655/out
