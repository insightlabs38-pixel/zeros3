#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 ZS4325_INPUT="$base/zs-mseed4325"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4330/out/qualification.exit || exit 0
test "$(cat studies/4329/out/qualification.exit)" = 0
test "$(cat studies/4330/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/mseed4330.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4325/acquire.py "$ZS4325_INPUT" > "$w/acquire.txt";cmp studies/4325/out/acquire.txt "$w/acquire.txt"
python studies/4326/reference.py "$ZS4325_INPUT" > "$w/physical.json";cmp studies/4326/out/result.json "$w/physical.json"
python studies/4327/acquire.py "$base/zs-mseed4327" > "$w/wheel.sha";cmp studies/4327/out/wheel.sha "$w/wheel.sha"
PYTHONPATH="$base/zs-mseed4327/vendor:$base/zs-array2093-vendor" python studies/4328/reference.py "$ZS4325_INPUT" "$w/physical.json" > "$w/ref.json";cmp studies/4328/out/result.json "$w/ref.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4329/out/candidate.patch)
export ZS4354_INPUT="$w/field-v3"
python studies/4352/acquire.py "$base/zs-mseed4352" > "$w/field-source.json";cmp studies/4352/out/source.json "$w/field-source.json"
python studies/4327/acquire.py "$base/zs-mseed4327" > "$w/field-wheel.sha";cmp studies/4327/out/wheel.sha "$w/field-wheel.sha"
PYTHONPATH="$base/zs-mseed4327/vendor:$base/zs-array2093-vendor" python studies/4354/produce.py "$base/zs-mseed4352/IU-ANMO-00-BHZ-20100227.mseed2" "$ZS4354_INPUT" > "$w/field-producer.json";cmp studies/4354/out/result.json "$w/field-producer.json"
python studies/4326/reference.py "$ZS4354_INPUT" > "$w/field-physical.json";cmp studies/4355/out/physical.json "$w/field-physical.json"
PYTHONPATH="$base/zs-mseed4327/vendor:$base/zs-array2093-vendor" python studies/4328/reference.py "$ZS4354_INPUT" "$w/field-physical.json" > "$w/field-samples.json";cmp studies/4355/out/samples.json "$w/field-samples.json"

blob=$(cat studies/4329/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4330/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4330 '^TestBacklogNativeMiniSEED3Samples4330$' producer_guard235_test.go owner_helpers1467_test.go studies/4330/out
