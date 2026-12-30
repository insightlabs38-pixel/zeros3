#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4442/out/qualification.exit || exit 0
test "$(cat studies/4414/out/qualification.exit)" = 0
test "$(cat studies/4442/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/aec4442.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4412_INPUT="$w/controls"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4407/producer.py "$base/zs-grib4374" "$ZS4407_INPUT" > "$w/producer.json";cmp studies/4407/out/result.json "$w/producer.json"
python studies/4412/producer.py "$ZS4407_INPUT" "$ZS4412_INPUT" > "$w/controls.json";cmp studies/4412/out/result.json "$w/controls.json"
python studies/4441/reference.py "$ZS4407_INPUT" "$ZS4412_INPUT" > "$w/ref.json";cmp studies/4441/out/result.json "$w/ref.json"
python studies/4442/directory.py > "$w/dir.json";cmp studies/4442/out/directory.json "$w/dir.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4414/out/candidate.patch)
blob=$(cat studies/4414/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4442/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4442 '^TestBacklogNativeAEC(4414|RSI4442)$' producer_guard235_test.go owner_helpers1467_test.go studies/4442/out
