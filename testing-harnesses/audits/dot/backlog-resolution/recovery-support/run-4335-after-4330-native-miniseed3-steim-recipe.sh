#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 ZS4325_INPUT="$base/zs-mseed4325"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4335/out/qualification.exit || exit 0
test "$(cat studies/4330/out/qualification.exit)" = 0
test "$(cat studies/4335/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/mseed4335.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4334_INPUT="$w/derived"
python studies/4325/acquire.py "$ZS4325_INPUT" > "$w/acquire.txt";cmp studies/4325/out/acquire.txt "$w/acquire.txt"
python studies/4326/reference.py "$ZS4325_INPUT" > "$w/physical.json";cmp studies/4326/out/result.json "$w/physical.json"
python studies/4327/acquire.py "$base/zs-mseed4327" > "$w/wheel.sha";cmp studies/4327/out/wheel.sha "$w/wheel.sha"
export PYTHONPATH="$base/zs-mseed4327/vendor:$base/zs-array2093-vendor"
python studies/4328/reference.py "$ZS4325_INPUT" "$w/physical.json" > "$w/sample.json";cmp studies/4328/out/result.json "$w/sample.json"
python studies/4333/reference.py "$ZS4325_INPUT" "$w/physical.json" "$w/sample.json" > "$w/ref.json";cmp studies/4333/out/result.json "$w/ref.json"
python studies/4334/produce.py "$ZS4325_INPUT" "$ZS4334_INPUT" > "$w/derived.json";cmp studies/4334/out/result.json "$w/derived.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4329 4330;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4330/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4335/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4335 '^TestBacklogNativeMiniSEED3SteimRecipe4335$' producer_guard235_test.go owner_helpers1467_test.go studies/4335/out
