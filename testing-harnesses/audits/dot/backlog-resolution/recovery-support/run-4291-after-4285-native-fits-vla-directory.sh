#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4291/out/qualification.exit || exit 0
test "$(cat studies/4285/out/qualification.exit)" = 0
test "$(cat studies/4291/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fitsvla4291.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/q-source"
python studies/4180/produce-q.py "$base/zs-fits4178" "$w/q-source/q-derived.fits" > "$w/q.sha"
test "$(sha256sum "$w/q-source/q-derived.fits"|cut -d' ' -f1)" = 03a51e29e3b99d1b4cef776c4b347675fedd091bd886d30d1b8ac3adb2522996
export ZS4286_INPUT="$w/short-encoded" ZS4289_INPUT="$w/mixed-encoded"
python studies/4286/producer.py "$base/zs-fits4178" "$w/q-source" "$ZS4286_INPUT" --only-valid > "$w/valid.json";cmp studies/4286/out/valid-replay.json "$w/valid.json"
python studies/4287/reference.py "$w/q-source" "$ZS4286_INPUT" > "$w/short.json";cmp studies/4287/out/result.json "$w/short.json"
python studies/4288/producer.py "$base/zs-fits4178" "$w/mixed" > "$w/mixed.json";cmp studies/4288/out/fixture.json "$w/mixed.json"
python studies/4289/producer.py "$w/mixed" "$w/mixed" "$ZS4289_INPUT" > "$w/mixed-encoded.json";cmp studies/4289/out/result.json "$w/mixed-encoded.json"
python studies/4290/reference.py "$w/mixed" "$ZS4289_INPUT" > "$w/mixed-array.json";cmp studies/4290/out/result.json "$w/mixed-array.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4179 4181 4285;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4285/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4291/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4291 '^TestBacklogNativeFITSCompressedVLA4291$' producer_guard235_test.go owner_helpers1467_test.go studies/4291/out
