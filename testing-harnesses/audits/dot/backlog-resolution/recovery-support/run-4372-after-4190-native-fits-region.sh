#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4372/out/qualification.exit || exit 0
test "$(cat studies/4190/out/qualification.exit)" = 0
test "$(cat studies/4372/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fitsregion4372.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4369_INPUT="$w/crossed"
python studies/4369/producer.py "$base/zs-fits4178" "$ZS4369_INPUT" > "$w/crossed.json";cmp studies/4369/out/result.json "$w/crossed.json"
python studies/4369/directory.py 4271 "$base/zs-fits4178" "$ZS4369_INPUT" > "$w/crossed-h.json";cmp studies/4369/out/hmeta.json "$w/crossed-h.json"
python studies/4369/directory.py 4268 "$base/zs-fits4178" "$ZS4369_INPUT" "$w/crossed-reference" > "$w/crossed-p.json";cmp studies/4369/out/pmeta.json "$w/crossed-p.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4179 4181 4190;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4190/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4372/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4372 '^TestBacklogNativeFITSRegion4372$' producer_guard235_test.go owner_helpers1467_test.go studies/4372/out
