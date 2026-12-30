#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4434/out/qualification.exit || exit 0
test "$(cat studies/4432/out/qualification.exit)" = 0
test "$(cat studies/4434/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/j2k4434.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4425_INPUT="$w/pillow" ZS4426_INPUT="$w/ffmpeg" ZS4428_INPUT="$w/controls"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4407/producer.py "$base/zs-grib4374" "$w/weather" > "$w/weather.json";cmp studies/4407/out/result.json "$w/weather.json"
python studies/4425/producer.py "$w/weather" "$ZS4425_INPUT" > "$w/pillow.json";cmp studies/4425/out/result.json "$w/pillow.json"
python studies/4426/producer.py "$w/weather" "$ZS4426_INPUT" > "$w/ffmpeg.json";cmp studies/4426/out/result.json "$w/ffmpeg.json"
python studies/4428/producer.py "$ZS4426_INPUT" "$ZS4428_INPUT" > "$w/controls.json";cmp studies/4428/out/result.json "$w/controls.json"
python studies/4433/reference.py "$ZS4425_INPUT" "$ZS4426_INPUT" "$ZS4428_INPUT" > "$w/views.json";cmp studies/4433/out/result.json "$w/views.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4429 4432;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4432/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4434/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4434 '^TestBacklogNativeJPEG2000GridView4434$' producer_guard235_test.go owner_helpers1467_test.go studies/4434/out
