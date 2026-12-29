#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3920/out/qualification.exit || exit 0
test "$(cat studies/3903/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/sql3920.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3903/out/candidate.patch)
blob=7fdabaeac47ec8338754da81c4ca2636a8fb8e6f;test "$(git hash-object "$w/zeros3.go")" = "$blob"
mkdir "$w/inputs" "$w/ranges"
python studies/3919/experiment.py "$w/inputs" >"$w/producer.json";cmp studies/3919/out/result.json "$w/producer.json"
export ZS3920_INPUT="$w/inputs" ZS3920_OUTPUT="$w/ranges"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3920 '^TestBacklogNativeSQLiteQuery3920$' owner_helpers1467_test.go studies/3920/out/native
test -z "$(ls -A "$w/inputs")"
python studies/3920/receive.py studies/3919/out/result.json "$w/ranges" >studies/3920/out/receiver.json
python studies/3920/receive.py studies/3919/out/result.json "$w/ranges" >studies/3920/out/receiver-replay.json
cmp studies/3920/out/receiver.json studies/3920/out/receiver-replay.json
echo 0 >studies/3920/out/qualification.exit
