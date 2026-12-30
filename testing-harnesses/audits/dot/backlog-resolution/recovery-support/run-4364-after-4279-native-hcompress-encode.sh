#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4364/out/qualification.exit || exit 0
test "$(cat studies/4279/out/qualification.exit)" = 0
test "$(cat studies/4364/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/hcomp4364.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4188_INPUT="$w/derived" ZS4275_INPUT="$w/control" ZS4277_INPUT="$w/scale-one" ZS4278_INPUT="$w/axes"
python studies/4188/model.py "$base/zs-fits4178" "$ZS4188_INPUT" > "$w/derived.json";cmp studies/4188/out/result.json "$w/derived.json"
python studies/4271/reference.py "$base/zs-fits4178" "$ZS4188_INPUT" > "$w/headers.json";cmp studies/4271/out/result.json "$w/headers.json"
python studies/4275/producer.py "$ZS4275_INPUT" > "$w/control.json";cmp studies/4275/out/result.json "$w/control.json"
python studies/4277/producer.py "$ZS4277_INPUT" "$ZS4275_INPUT" > "$w/scale-one.json";cmp studies/4277/out/result.json "$w/scale-one.json"
python studies/4278/producer.py "$ZS4278_INPUT" > "$w/axes.json";cmp studies/4278/out/result.json "$w/axes.json"
python studies/4362/reference.py "$base/zs-fits4178" "$ZS4188_INPUT" > "$w/forward.json";cmp studies/4362/out/result.json "$w/forward.json"
python studies/4363/reference.py "$base/zs-fits4178" "$ZS4188_INPUT" "$ZS4275_INPUT" "$ZS4277_INPUT" "$ZS4278_INPUT" > "$w/ref.json";cmp studies/4363/out/result.json "$w/ref.json"
export ZS4369_INPUT="$w/crossed"
python studies/4369/producer.py "$base/zs-fits4178" "$ZS4369_INPUT" > "$w/crossed.json";cmp studies/4369/out/result.json "$w/crossed.json"
python studies/4369/directory.py 4271 "$base/zs-fits4178" "$ZS4369_INPUT" > "$w/crossed-h.json";cmp studies/4369/out/hmeta.json "$w/crossed-h.json"
python studies/4369/directory.py 4268 "$base/zs-fits4178" "$ZS4369_INPUT" "$w/crossed-reference" > "$w/crossed-p.json";cmp studies/4369/out/pmeta.json "$w/crossed-p.json"
python studies/4371/reference.py "$base/zs-fits4178" "$ZS4369_INPUT" > "$w/crossed-forward.json";cmp studies/4371/out/result.json "$w/crossed-forward.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4279/out/candidate.patch)
blob=$(cat studies/4279/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4364/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4364 '^TestBacklogNativeHCompressEncode4364$' producer_guard235_test.go owner_helpers1467_test.go studies/4364/out
