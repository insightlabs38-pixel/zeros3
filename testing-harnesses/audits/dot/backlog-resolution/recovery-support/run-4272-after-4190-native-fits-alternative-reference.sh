#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4272/out/qualification.exit || exit 0
test "$(cat studies/4190/out/qualification.exit)" = 0
test "$(cat studies/4272/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fitsalt4272.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4188_INPUT="$w/derived"
python studies/4188/model.py "$base/zs-fits4178" "$ZS4188_INPUT" > "$w/derived.json";cmp studies/4188/out/result.json "$w/derived.json"
python studies/4268/reference.py "$base/zs-fits4178" "$ZS4188_INPUT" "$w/plio" > "$w/plio.json";cmp studies/4268/out/result.json "$w/plio.json"
python studies/4271/reference.py "$base/zs-fits4178" "$ZS4188_INPUT" > "$w/hcomp.json";cmp studies/4271/out/result.json "$w/hcomp.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4179 4181 4190;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4190/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4272 '^TestBacklogNativeFITSAlternativeTiles4272$' owner_helpers1467_test.go studies/4272/out
