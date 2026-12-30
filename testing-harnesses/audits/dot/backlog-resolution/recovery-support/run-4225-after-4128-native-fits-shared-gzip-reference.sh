#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4225/out/qualification.exit || exit 0
test "$(cat studies/4128/out/qualification.exit)" = 0
test "$(cat studies/4195/out/qualification.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fits4225.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4186_FIXTURES="$w/input";python studies/4186/producer.py "$base/zs-fits4178" "$ZS4186_FIXTURES" > "$w/actual.json";cmp studies/4186/out/fixture-manifest.json "$w/actual.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4114 4115 4119 4129 4125 4128;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4128/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4225 '^TestBacklogNativeFITSGzipFamily4225$' owner_helpers1467_test.go studies/4225/out
