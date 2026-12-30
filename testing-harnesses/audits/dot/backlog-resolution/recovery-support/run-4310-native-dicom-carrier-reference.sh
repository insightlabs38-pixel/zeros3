#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4310/out/qualification.exit || exit 0
w=$(mktemp -d "$TMPDIR/dicomcarrier4310.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4296_INPUT="$base/zs-dicom4296" ZS4308_INPUT="$base/zs-dicom4308"
python studies/4296/acquire.py "$ZS4296_INPUT" > "$w/wheel.sha";cmp studies/4296/out/wheel.sha "$w/wheel.sha"
python studies/4308/acquire.py "$ZS4296_INPUT" "$ZS4308_INPUT" > "$w/large.json";cmp studies/4308/out/source.json "$w/large.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4310 '^TestBacklogNativeDICOMCanonicalCarrier4310$' owner_helpers1467_test.go studies/4310/out
