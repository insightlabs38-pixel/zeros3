#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3940/out/qualification.exit || exit 0
test "$(cat studies/3927/out/qualification.exit)" = 0
test "$(cat studies/3934/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/cache3940.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3903/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3927/out/candidate.patch)
blob=f8b982ace8fabb61c90b213d6b645956d4e53385;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3940/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3940/native.patch)" = ba30a8d1ad28c35e2d22c183a7f398546fd26cf9
cmp studies/3940/stock_oracle_test.go studies/3927/regression_test.go
mkdir "$w/inputs" "$w/ranges"
python studies/3932/experiment.py "$w/inputs" >"$w/producer.json";cmp studies/3932/out/result.json "$w/producer.json"
export ZS3940_INPUT="$w/inputs" ZS3940_OUTPUT="$w/ranges"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3940 '^TestBacklogNative(HistoricalProofCache3940|ProofCacheOwnership3927)$' producer_guard235_test.go owner_helpers1467_test.go studies/3940/out/native
python studies/3934/receive.py studies/3932/out/result.json "$w/ranges" >studies/3940/out/receiver.json
python studies/3934/receive.py studies/3932/out/result.json "$w/ranges" >studies/3940/out/receiver-replay.json
cmp studies/3940/out/receiver.json studies/3940/out/receiver-replay.json
cmp studies/3934/out/receiver.json studies/3940/out/receiver.json
echo 0 >studies/3940/out/qualification.exit
