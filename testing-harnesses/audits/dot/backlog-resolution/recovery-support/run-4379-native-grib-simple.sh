#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4379/out/qualification.exit || exit 0
test "$(cat studies/4379/out/preflight.exit)" = 0
export ZS4374_INPUT="$base/zs-grib4374"
python studies/4374/acquire.py "$ZS4374_INPUT"
w=$(mktemp -d "$TMPDIR/grib4379.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4375/reference.py "$ZS4374_INPUT" > "$w/physical.json";cmp studies/4375/out/result.json "$w/physical.json"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4376/external.py "$ZS4374_INPUT" > "$w/external.json";cmp studies/4376/out/result.json "$w/external.json"
python studies/4378/reference.py "$ZS4374_INPUT" > "$w/simple.json";cmp studies/4378/out/result.json "$w/simple.json"
export ZS4381_INPUT="$w/decimal-controls" ZS4389_INPUT="$w/other-decimal"
python studies/4381/producer.py "$ZS4374_INPUT" "$ZS4381_INPUT" > "$w/decimal.json";cmp studies/4381/out/result.json "$w/decimal.json"
python studies/4388/reference.py "$ZS4381_INPUT" > "$w/decimal-ref.json";cmp studies/4388/out/result.json "$w/decimal-ref.json"
python studies/4389/producer.py "$ZS4374_INPUT" "$ZS4389_INPUT" > "$w/other.json";cmp studies/4389/out/result.json "$w/other.json"
python studies/4388/reference.py "$ZS4389_INPUT" studies/4389/out/result.json > "$w/other-ref.json";cmp studies/4390/out/result.json "$w/other-ref.json"
export ZS4402_INPUT="$w/equivalent"
python studies/4402/producer.py "$ZS4374_INPUT" "$ZS4402_INPUT" > "$w/equivalent.json";cmp studies/4402/out/result.json "$w/equivalent.json"
python studies/4403/reference.py "$ZS4402_INPUT" > "$w/equivalent-ref.json";cmp studies/4403/out/result.json "$w/equivalent-ref.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4379/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4379 '^TestBacklogNativeGRIBSimple4379$' producer_guard235_test.go owner_helpers1467_test.go studies/4379/out
