#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3898/out/qualification.exit;then exit 0;fi
test "$(cat studies/3879/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/proof3898.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch)
blob=39f23b51f7dbc387ef96eb8d8e50bbbd5c91baf7;test "$(git hash-object "$w/zeros3.go")" = "$blob"
mkdir "$w/inputs" "$w/ranges"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3898/producer.py studies/3837/out/producer.json studies/3896/out/result.json "$w/inputs" >"$w/producer.json";cmp studies/3898/out/producer.json "$w/producer.json"
export ZS3898_INPUT="$w/inputs" ZS3898_OUTPUT="$w/ranges"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3898 '^TestBacklogNativeHistoricalArrowFooter3898$' owner_helpers1467_test.go studies/3898/out/native
PYTHONPATH="$base/zs-array2093-vendor" python studies/3898/receive.py studies/3898/out/producer.json "$w/ranges" >studies/3898/out/receiver.json
PYTHONPATH="$base/zs-array2093-vendor" python studies/3898/receive.py studies/3898/out/producer.json "$w/ranges" >studies/3898/out/receiver-replay.json
cmp studies/3898/out/receiver.json studies/3898/out/receiver-replay.json
echo 0 >studies/3898/out/qualification.exit
