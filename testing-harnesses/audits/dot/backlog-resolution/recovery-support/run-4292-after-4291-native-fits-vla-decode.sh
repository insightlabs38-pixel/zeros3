#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4292/out/qualification.exit || exit 0
test "$(cat studies/4291/out/qualification.exit)" = 0
test "$(cat studies/4292/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fitsvla4292.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/q-source"
python studies/4180/produce-q.py "$base/zs-fits4178" "$w/q-source/q-derived.fits" > "$w/q.sha"
test "$(sha256sum "$w/q-source/q-derived.fits"|cut -d' ' -f1)" = 03a51e29e3b99d1b4cef776c4b347675fedd091bd886d30d1b8ac3adb2522996
export ZS4286_INPUT="$w/short-encoded" ZS4289_INPUT="$w/mixed-encoded" ZS4293_INPUT="$w/gzip1-encoded" ZS4295_INPUT="$w/large-encoded" ZS4252_INPUT="$base/zs-fits4252"
python studies/4286/producer.py "$base/zs-fits4178" "$w/q-source" "$ZS4286_INPUT" --only-valid > "$w/valid.json";cmp studies/4286/out/valid-replay.json "$w/valid.json"
python studies/4287/reference.py "$w/q-source" "$ZS4286_INPUT" > "$w/short.json";cmp studies/4287/out/result.json "$w/short.json"
python studies/4288/producer.py "$base/zs-fits4178" "$w/mixed" > "$w/mixed.json";cmp studies/4288/out/fixture.json "$w/mixed.json"
python studies/4289/producer.py "$w/mixed" "$w/mixed" "$ZS4289_INPUT" > "$w/mixed-encoded.json";cmp studies/4289/out/result.json "$w/mixed-encoded.json"
python studies/4290/reference.py "$w/mixed" "$ZS4289_INPUT" > "$w/mixed-array.json";cmp studies/4290/out/result.json "$w/mixed-array.json"
python studies/4293/producer.py "$w/mixed" "$w/mixed" "$ZS4293_INPUT" > "$w/gzip1.json";cmp studies/4293/out/result.json "$w/gzip1.json"
python studies/4293/reference.py "$w/mixed" "$ZS4293_INPUT" > "$w/gzip1-array.json";cmp studies/4293/out/column-reference.json "$w/gzip1-array.json"
bash studies/4252/acquire.sh "$ZS4252_INPUT" > "$w/tess.sha256";cmp studies/4252/out/source.sha256 "$w/tess.sha256"
python studies/4294/producer.py "$ZS4252_INPUT" "$w/large" > "$w/large.json";cmp studies/4294/out/fixture.json "$w/large.json"
python studies/4295/producer.py "$w/large" "$w/large" "$ZS4295_INPUT" > "$w/large-encoded.json";cmp studies/4295/out/result.json "$w/large-encoded.json"
python studies/4295/reference.py "$w/large" "$ZS4295_INPUT" > "$w/large-array.json";cmp studies/4295/out/column-reference.json "$w/large-array.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4179 4181 4285 4291;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4291/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4292/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4292 '^TestBacklogNativeFITSExactVLA4292$' producer_guard235_test.go owner_helpers1467_test.go studies/4292/out
