#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4174/out/qualification.exit || exit 0
test "$(cat studies/4125/out/qualification.exit)" = 0
test "$(cat studies/4174/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/composite4174.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4173_INPUT="$w/arrow";bash studies/4173/fixtures.sh "$ZS4173_INPUT" > "$w/partition.json";cmp studies/4173/out/partition.json "$w/partition.json"
d="$base/zs-genomic4088";bash studies/4088/acquire.sh "$d"
if ! test -f "$d/chromFaMasked.tar.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/sacCer3/bigZips/chromFaMasked.tar.gz -o "$d/chromFaMasked.tar.gz";fi
echo "a1d56df113d6b5e2f592f9a8fe9ddfe4a6a7397636b46064b6ff35eb3eed2bc1  $d/chromFaMasked.tar.gz"|sha256sum -c -
python studies/4125/producer.py "$w/input" "$d" > "$w/manifest.json";cmp studies/4125/out/fixture-manifest.json "$w/manifest.json"
export ZS4125_INPUT="$w/input" ZS4125_MANIFEST="$w/manifest.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4114 4115 4119 4129 4125;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4125/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4174/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4174 '^Test(BacklogNativeCompositeCompact4174|BacklogNativeCompositeTar4125|CompositeCompactCodec4174)$' producer_guard235_test.go owner_helpers1467_test.go studies/4174/out
