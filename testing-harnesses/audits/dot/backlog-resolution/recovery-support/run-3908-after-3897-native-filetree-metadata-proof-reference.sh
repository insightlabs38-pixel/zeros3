#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3908/out/qualification.exit;then exit 0;fi
test "$(cat studies/3897/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/meta3908.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3897/out/candidate.patch)
blob=6cb42ba9af5475a364069c0703bad8e06034c517;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python -I studies/3718/producer.py "$base" >"$base/zs-workset3718/reproduced.json";cmp studies/3718/out/fixture.json "$base/zs-workset3718/reproduced.json";cmp studies/3718/out/manifest.json "$base/zs-workset3718/manifest.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3908 '^TestBacklogNativeMetadataProof3908$' owner_helpers1467_test.go studies/3908/out
