#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 ZS4252_INPUT="$base/zs-fits4252" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4253/out/qualification.exit || exit 0
test "$(cat studies/4248/out/qualification.exit)" = 0
test "$(cat studies/4253/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/fitstess4253.XXXXXX");trap 'rm -rf "$w"' EXIT
bash studies/4252/acquire.sh "$ZS4252_INPUT" > "$w/source.sha256";cmp studies/4252/out/source.sha256 "$w/source.sha256"
python studies/4252/reference.py "$ZS4252_INPUT" > "$w/witness.json";cmp studies/4252/out/result.json "$w/witness.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4179 4181 4248;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4248/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4253/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4253 '^TestBacklogNativeFITSTESSProjection4253$' producer_guard235_test.go owner_helpers1467_test.go studies/4253/out
