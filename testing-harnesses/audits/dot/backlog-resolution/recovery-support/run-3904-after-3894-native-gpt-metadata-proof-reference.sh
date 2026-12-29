#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3904/out/qualification.exit;then exit 0;fi
test "$(cat studies/3894/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/gpt3904.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3894/out/candidate.patch)
blob=daf01055b97f477305789470e4f7fd69468cace5;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3904/producer.py "$base" studies/3427/out/result.json >"$w/producer.json";cmp studies/3904/out/producer.json "$w/producer.json"
mkdir "$w/ranges";export ZS3904_OUT="$w/ranges"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3904 '^TestBacklogNativeGPTProof3904$' owner_helpers1467_test.go studies/3904/out/native
python studies/3904/receive.py "$base" studies/3904/out/producer.json "$w/ranges" >studies/3904/out/receiver.json
python studies/3904/receive.py "$base" studies/3904/out/producer.json "$w/ranges" >studies/3904/out/receiver-replay.json
cmp studies/3904/out/receiver.json studies/3904/out/receiver-replay.json
echo 0 >studies/3904/out/qualification.exit
