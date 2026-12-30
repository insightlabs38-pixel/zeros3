#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4420/out/qualification.exit || exit 0
test "$(cat studies/4420/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/png4420.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4421_INPUT="$w/controls"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4407/producer.py "$base/zs-grib4374" "$ZS4407_INPUT" > "$w/actual.json";cmp studies/4407/out/result.json "$w/actual.json"
python studies/4418/reference.py "$ZS4407_INPUT" > "$w/raw.json";cmp studies/4418/out/result.json "$w/raw.json"
python studies/4421/producer.py "$base/zs-grib4374" "$ZS4421_INPUT" > "$w/controls.json";cmp studies/4421/out/result.json "$w/controls.json"
python studies/4422/reference.py "$ZS4421_INPUT" > "$w/control-ref.json";cmp studies/4422/out/result.json "$w/control-ref.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4420/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4420 '^TestBacklogNativeGRIBPNG4420$' producer_guard235_test.go owner_helpers1467_test.go studies/4420/out
