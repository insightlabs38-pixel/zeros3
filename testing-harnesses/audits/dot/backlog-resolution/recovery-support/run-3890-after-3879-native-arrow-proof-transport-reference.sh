#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3890/out/qualification.exit;then exit 0;fi
test "$(cat studies/3879/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/proof3890.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch)
blob=39f23b51f7dbc387ef96eb8d8e50bbbd5c91baf7;test "$(git hash-object "$w/zeros3.go")" = "$blob"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3837/producer.py studies/3731/out/producer.json >"$w/3837.json";cmp studies/3837/out/producer.json "$w/3837.json"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3887/analyze.py studies/3837/out/producer.json studies/3886/out/result.json >"$w/3887.json";cmp studies/3887/out/result.json "$w/3887.json"
mkdir "$w/range-bytes";export ZS3888_OUT="$w/range-bytes"
# The native reference helper writes its exit before the external receiver step.
# Use a separate gate output and only set top-level qualification after both controls.
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3890 '^TestBacklogNativeArrowProofTransport3890$' owner_helpers1467_test.go studies/3890/out/native
PYTHONPATH="$base/zs-array2093-vendor" python studies/3890/receive.py studies/3887/out/result.json "$w/range-bytes" >studies/3890/out/receiver.json
PYTHONPATH="$base/zs-array2093-vendor" python studies/3890/receive.py studies/3887/out/result.json "$w/range-bytes" >studies/3890/out/receiver-replay.json
cmp studies/3890/out/receiver.json studies/3890/out/receiver-replay.json
echo 0 >studies/3890/out/qualification.exit
