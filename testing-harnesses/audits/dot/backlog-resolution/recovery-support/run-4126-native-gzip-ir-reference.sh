#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4126_INPUT="$base/zs-genomic4088"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4126/out/qualification.exit || exit 0
bash studies/4088/acquire.sh "$ZS4126_INPUT"
if ! test -f "$ZS4126_INPUT/chromFaMasked.tar.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/sacCer3/bigZips/chromFaMasked.tar.gz -o "$ZS4126_INPUT/chromFaMasked.tar.gz";fi
echo "a1d56df113d6b5e2f592f9a8fe9ddfe4a6a7397636b46064b6ff35eb3eed2bc1  $ZS4126_INPUT/chromFaMasked.tar.gz"|sha256sum -c -
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4126 '^TestBacklogNativeOriginalGzipIR4126$' owner_helpers1467_test.go studies/4126/out
