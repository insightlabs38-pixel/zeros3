#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4385/out/qualification.exit || exit 0
test "$(cat studies/4385/out/preflight.exit)" = 0
export ZS4374_INPUT="$base/zs-grib4374"
python studies/4374/acquire.py "$ZS4374_INPUT"
w=$(mktemp -d "$TMPDIR/grib4385.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4381_INPUT="$w/controls" ZS4383_INPUT="$w/spatial" ZS4386_INPUT="$w/secondary" ZS4391_INPUT="$w/signed"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4380/reference.py "$ZS4374_INPUT" > "$w/actual.json";cmp studies/4380/out/result.json "$w/actual.json"
python studies/4381/producer.py "$ZS4374_INPUT" "$ZS4381_INPUT" > "$w/controls.json";cmp studies/4381/out/result.json "$w/controls.json"
python studies/4382/reference.py "$ZS4381_INPUT" > "$w/groups.json";cmp studies/4382/out/result.json "$w/groups.json"
python studies/4383/producer.py "$ZS4374_INPUT" "$ZS4383_INPUT" > "$w/spatial.json";cmp studies/4383/out/result.json "$w/spatial.json"
python studies/4382/reference.py "$ZS4383_INPUT" studies/4383/out/result.json > "$w/orders.json";cmp studies/4384/out/result.json "$w/orders.json"
python studies/4386/producer.py "$ZS4374_INPUT" "$ZS4386_INPUT" > "$w/secondary.json";cmp studies/4386/out/result.json "$w/secondary.json"
python studies/4382/reference.py "$ZS4386_INPUT" studies/4386/out/result.json > "$w/missing.json";cmp studies/4387/out/result.json "$w/missing.json"
python studies/4391/producer.py "$ZS4374_INPUT" "$ZS4391_INPUT" > "$w/signed.json";cmp studies/4391/out/result.json "$w/signed.json"
python studies/4382/reference.py "$ZS4391_INPUT" studies/4391/out/result.json > "$w/signed-ref.json";cmp studies/4392/out/result.json "$w/signed-ref.json"
export ZS4402_INPUT="$w/equivalent"
python studies/4402/producer.py "$ZS4374_INPUT" "$ZS4402_INPUT" > "$w/equivalent.json";cmp studies/4402/out/result.json "$w/equivalent.json"
python studies/4403/reference.py "$ZS4402_INPUT" > "$w/equivalent-ref.json";cmp studies/4403/out/result.json "$w/equivalent-ref.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4385/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4385 '^TestBacklogNativeGRIBComplex4385$' producer_guard235_test.go owner_helpers1467_test.go studies/4385/out
