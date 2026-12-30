#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 ZS4325_INPUT="$base/zs-mseed4325"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4347/out/qualification.exit || exit 0
test "$(cat studies/4332/out/qualification.exit)" = 0
test "$(cat studies/4347/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/mseed4347.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4325/acquire.py "$ZS4325_INPUT" > "$w/acquire.txt";cmp studies/4325/out/acquire.txt "$w/acquire.txt"
python studies/4326/reference.py "$ZS4325_INPUT" > "$w/physical.json";cmp studies/4326/out/result.json "$w/physical.json"
python studies/4331/reference.py "$w/physical.json" > "$w/nominal.json";cmp studies/4331/out/result.json "$w/nominal.json"
python studies/4346/reference.py "$w/physical.json" "$w/nominal.json" > "$w/index.json";cmp studies/4346/out/result.json "$w/index.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4329 4332;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4332/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4347/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4347 '^TestBacklogNativeMiniSEED3NominalIndex4347$' producer_guard235_test.go owner_helpers1467_test.go studies/4347/out
