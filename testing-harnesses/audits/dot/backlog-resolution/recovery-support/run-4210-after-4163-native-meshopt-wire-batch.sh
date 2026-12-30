#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4210/out/qualification.exit || exit 0
test "$(cat studies/4163/out/qualification.exit)" = 0
test "$(cat studies/4210/out/preflight.exit)" = 0
bash studies/4151/acquire.sh "$base/zs-meshopt4151"
(cd "$base/zs-meshopt4151";sha256sum -c /tmp/zs-resume/studies/4151/out/source.sha256)
w=$(mktemp -d "$TMPDIR/meshrecipebatch4210.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/attrs";node studies/4158/producer.mjs "$base/zs-meshopt4151" "$w/attrs" >"$w/manifest.json";cmp studies/4158/out/fixture-manifest.json "$w/manifest.json";export ZS4158_FIXTURES="$w/attrs"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4160 4163;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4163/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4210/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4210 '^TestBacklogNativeMeshoptWireBatch4210$' producer_guard235_test.go owner_helpers1467_test.go studies/4210/out
