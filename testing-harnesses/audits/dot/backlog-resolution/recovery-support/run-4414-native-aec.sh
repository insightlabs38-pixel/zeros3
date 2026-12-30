#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4414/out/qualification.exit || exit 0
test "$(cat studies/4414/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/aec4414.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4412_INPUT="$w/controls"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4407/producer.py "$base/zs-grib4374" "$ZS4407_INPUT" > "$w/producer.json";cmp studies/4407/out/result.json "$w/producer.json"
python studies/4408/reference.py "$ZS4407_INPUT" > "$w/actual.json";cmp studies/4408/out/result.json "$w/actual.json"
python studies/4409/reference.py "$ZS4407_INPUT" > "$w/recipe.json";cmp studies/4409/out/result.json "$w/recipe.json"
python studies/4411/reference.py "$ZS4407_INPUT" > "$w/canonical.json";cmp studies/4411/out/result.json "$w/canonical.json"
python studies/4412/producer.py "$ZS4407_INPUT" "$ZS4412_INPUT" > "$w/controls.json";cmp studies/4412/out/result.json "$w/controls.json"
python studies/4413/reference.py "$ZS4412_INPUT" > "$w/control-proof.json";cmp studies/4413/out/result.json "$w/control-proof.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4414/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4414 '^TestBacklogNativeAEC4414$' producer_guard235_test.go owner_helpers1467_test.go studies/4414/out
