#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4366/out/qualification.exit || exit 0
test "$(cat studies/4281/out/qualification.exit)" = 0
test "$(cat studies/4366/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fitsplio4366.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4188_INPUT="$w/real-derived" ZS4269_INPUT="$w/controls" ZS4280_INPUT="$w/legacy"
python studies/4188/model.py "$base/zs-fits4178" "$ZS4188_INPUT" > "$w/derived.json";cmp studies/4188/out/result.json "$w/derived.json"
python studies/4268/reference.py "$base/zs-fits4178" "$ZS4188_INPUT" "$w/reference" > "$w/reference.json";cmp studies/4268/out/result.json "$w/reference.json"
python studies/4269/producer.py "$ZS4269_INPUT" > "$w/control.json";cmp studies/4269/out/result.json "$w/control.json"
python studies/4280/reference.py "$ZS4269_INPUT" "$ZS4280_INPUT" > "$w/legacy.json";cmp studies/4280/out/result.json "$w/legacy.json"
python studies/4365/reference.py > "$w/forward.json";cmp studies/4365/out/result.json "$w/forward.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4281/out/candidate.patch)
export ZS4369_INPUT="$w/crossed"
python studies/4369/producer.py "$base/zs-fits4178" "$ZS4369_INPUT" > "$w/crossed.json";cmp studies/4369/out/result.json "$w/crossed.json"
python studies/4369/directory.py 4268 "$base/zs-fits4178" "$ZS4369_INPUT" "$w/crossed-reference" > "$w/crossed-p.json";cmp studies/4369/out/pmeta.json "$w/crossed-p.json"
blob=$(cat studies/4281/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4366/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4366 '^TestBacklogNativeFITSPLIOEncode4366$' producer_guard235_test.go owner_helpers1467_test.go studies/4366/out
