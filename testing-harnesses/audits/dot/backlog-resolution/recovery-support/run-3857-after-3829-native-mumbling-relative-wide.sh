#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3857/out/qualification.exit;then exit 0;fi
test "$(cat studies/3829/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/mumbling3857.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3795/out/candidate.patch)
blob=$(cat studies/3795/out/final-engine.txt);test "$blob" = 59c25d0a7bf047d231721e11e3b99f2938ec2d61;test "$(git hash-object "$w/zeros3.go")" = "$blob"
sha256sum -c studies/3751/out/fixture.sha256
mkdir -p "$base/zs-mumbling3751";tar -xzf studies/3751/out/native-fixture.tar.gz -C "$base/zs-mumbling3751"
python studies/3754/producer.py "$base" >"$w/v4.json";cmp studies/3754/out/producer.json "$w/v4.json"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3797/producer.py "$base" >"$w/field.json";cmp studies/3797/out/producer.json "$w/field.json"
python studies/3829/producer.py "$base" >"$w/wide.json";cmp studies/3829/out/wide-producers.json "$w/wide.json"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3829/out/candidate.patch)
blob=$(cat studies/3829/out/final-engine.txt);test "$blob" = c19ef1b49007f7de7bdb93e0b95babd13a4b2b10;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3856/producer.py "$base" >"$w/maxwide.json";cmp studies/3856/out/producers.json "$w/maxwide.json"
python studies/3857/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3857 '^TestBacklogNativeMumbling(ManifestAPI3795|FieldIdentity3797|RelativeWide3857)$' producer_guard235_test.go owner_helpers1467_test.go studies/3857/out
