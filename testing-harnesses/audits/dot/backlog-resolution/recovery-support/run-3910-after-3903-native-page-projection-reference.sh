#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3910/out/qualification.exit;then exit 0;fi
test "$(cat studies/3903/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/proof3910.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3903/out/candidate.patch)
blob=7fdabaeac47ec8338754da81c4ca2636a8fb8e6f;test "$(git hash-object "$w/zeros3.go")" = "$blob"
mkdir "$w/inputs" "$w/ranges"
python studies/3909/producer.py "$w/inputs" >"$w/producer.json";cmp studies/3909/out/producer.json "$w/producer.json"
export ZS3910_INPUT="$w/inputs" ZS3910_OUTPUT="$w/ranges"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3910 '^TestBacklogNativePageProjection3910$' owner_helpers1467_test.go studies/3910/out/native
test -z "$(ls -A "$w/inputs")"
python studies/3910/receive.py studies/3909/out/producer.json studies/3909/out/result.json "$w/ranges" >studies/3910/out/receiver.json
python studies/3910/receive.py studies/3909/out/producer.json studies/3909/out/result.json "$w/ranges" >studies/3910/out/receiver-replay.json
cmp studies/3910/out/receiver.json studies/3910/out/receiver-replay.json
echo 0 >studies/3910/out/qualification.exit
