#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-dicom4296/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4429/out/qualification.exit || exit 0
test "$(cat studies/4429/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/j2k4429.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4424_INPUT="$w/original" ZS4425_INPUT="$w/pillow" ZS4426_INPUT="$w/ffmpeg" ZS4428_INPUT="$w/controls"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4296/acquire.py "$base/zs-dicom4296" > "$w/dicom.sha";cmp studies/4296/out/wheel.sha "$w/dicom.sha"
python studies/4407/producer.py "$base/zs-grib4374" "$w/weather" > "$w/weather.json";cmp studies/4407/out/result.json "$w/weather.json"
python studies/4424/acquire.py "$w/weather" "$base/zs-dicom4296/vendor/pydicom/data/test_files" "$ZS4424_INPUT" > "$w/original.json";cmp studies/4424/out/result.json "$w/original.json"
python studies/4425/producer.py "$w/weather" "$ZS4425_INPUT" > "$w/pillow.json";cmp studies/4425/out/result.json "$w/pillow.json"
python studies/4426/producer.py "$w/weather" "$ZS4426_INPUT" > "$w/ffmpeg.json";cmp studies/4426/out/result.json "$w/ffmpeg.json"
python studies/4427/reference.py "$ZS4424_INPUT" "$ZS4425_INPUT" "$ZS4426_INPUT" > "$w/physical.json";cmp studies/4427/out/result.json "$w/physical.json"
python studies/4428/producer.py "$ZS4426_INPUT" "$ZS4428_INPUT" > "$w/control.json";cmp studies/4428/out/result.json "$w/control.json"
python studies/4430/reference.py "$ZS4428_INPUT" > "$w/control-ref.json";cmp studies/4430/out/result.json "$w/control-ref.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4429/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4429 '^TestBacklogNativeJPEG2000Physical4429$' producer_guard235_test.go owner_helpers1467_test.go studies/4429/out
