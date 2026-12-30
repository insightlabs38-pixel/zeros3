#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4313/out/qualification.exit || exit 0
test "$(cat studies/4313/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/jls4313.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4311_INPUT="$base/zs-jls4311"
python studies/4296/acquire.py "$base/zs-dicom4296" > "$w/dicom.sha";cmp studies/4296/out/wheel.sha "$w/dicom.sha"
python studies/4306/acquire.py "$base/zs-jls4306" > "$w/jls.sha";cmp studies/4306/out/wheel.sha "$w/jls.sha"
python studies/4308/acquire.py "$base/zs-dicom4296" "$base/zs-dicom4308" > "$w/large-source.json";cmp studies/4308/out/source.json "$w/large-source.json"
export PYTHONPATH="$base/zs-dicom4296/vendor:$base/zs-jls4306/vendor:$base/zs-array2093-vendor"
python studies/4311/produce.py "$base" "$ZS4311_INPUT" > "$w/producer.json";cmp studies/4311/out/result.json "$w/producer.json"
python studies/4312/reference.py "$ZS4311_INPUT" "$w/producer.json" > "$w/ref.json" 2> "$w/ref.log";cmp studies/4312/out/result.json "$w/ref.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4313/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4313 '^TestBacklogNativeJPEGLS4313$' producer_guard235_test.go owner_helpers1467_test.go studies/4313/out
