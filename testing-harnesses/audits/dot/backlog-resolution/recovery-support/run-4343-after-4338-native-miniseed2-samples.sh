#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 ZS4336_INPUT="$base/zs-mseed4336"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4343/out/qualification.exit || exit 0
test "$(cat studies/4338/out/qualification.exit)" = 0
test "$(cat studies/4343/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/mseed24343.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4336/acquire.py "$ZS4336_INPUT" > "$w/acquire.txt";cmp studies/4336/out/acquire.txt "$w/acquire.txt"
python studies/4327/acquire.py "$base/zs-mseed4327" > "$w/wheel.sha";cmp studies/4327/out/wheel.sha "$w/wheel.sha"
export PYTHONPATH="$base/zs-mseed4327/vendor:$base/zs-array2093-vendor"
python studies/4337/reference.py "$ZS4336_INPUT" > "$w/physical.json";cmp studies/4337/out/result.json "$w/physical.json"
python studies/4339/reference.py "$ZS4336_INPUT" "$w/physical.json" > "$w/ref.json";cmp studies/4339/out/result.json "$w/ref.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4338/out/candidate.patch)
export ZS4352_INPUT="$base/zs-mseed4352"
python studies/4352/acquire.py "$ZS4352_INPUT" > "$w/field-source.json";cmp studies/4352/out/source.json "$w/field-source.json"
PYTHONPATH="$base/zs-mseed4327/vendor:$base/zs-array2093-vendor" python studies/4337/reference.py "$ZS4352_INPUT" > "$w/field-physical.json";cmp studies/4353/out/physical.json "$w/field-physical.json"
PYTHONPATH="$base/zs-mseed4327/vendor:$base/zs-array2093-vendor" python studies/4339/reference.py "$ZS4352_INPUT" "$w/field-physical.json" > "$w/field-samples.json";cmp studies/4353/out/samples.json "$w/field-samples.json"

blob=$(cat studies/4338/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4343/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4343 '^TestBacklogNativeMiniSEED2Samples4343$' producer_guard235_test.go owner_helpers1467_test.go studies/4343/out
