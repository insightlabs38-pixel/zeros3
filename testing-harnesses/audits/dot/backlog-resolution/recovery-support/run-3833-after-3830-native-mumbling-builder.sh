#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3833/out/qualification.exit;then exit 0;fi
test "$(cat studies/3795/out/qualification.exit)" = 0
test "$(cat studies/3830/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/mumbling3833.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3795/out/candidate.patch)
blob=$(cat studies/3795/out/final-engine.txt);test "$blob" = 59c25d0a7bf047d231721e11e3b99f2938ec2d61;test "$(git hash-object "$w/zeros3.go")" = "$blob"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3830/out/candidate.patch)
blob=$(cat studies/3830/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"

sha256sum -c studies/3751/out/fixture.sha256
mkdir -p "$base/zs-mumbling3751";tar -xzf studies/3751/out/native-fixture.tar.gz -C "$base/zs-mumbling3751"
python studies/3754/producer.py "$base" >"$w/v4.json";cmp studies/3754/out/producer.json "$w/v4.json"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3797/producer.py "$base" >"$w/field.json";cmp studies/3797/out/producer.json "$w/field.json"
python studies/3829/producer.py "$base" >"$w/wide.json";cmp studies/3829/out/wide-producers.json "$w/wide.json"
python studies/3833/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3833 '^TestBacklogNativeMumbling(ManifestAPI3795|FieldIdentity3797|Encode3830|Builder3833)$' producer_guard235_test.go owner_helpers1467_test.go studies/3833/out
