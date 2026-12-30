#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4177/out/qualification.exit || exit 0
test "$(cat studies/4161/out/qualification.exit)" = 0
test "$(cat studies/4177/out/preflight.exit)" = 0
bash studies/4151/acquire.sh "$base/zs-meshopt4151";bash studies/4147/acquire.sh "$base/zs-gltf4147"
(cd "$base/zs-meshopt4151";sha256sum -c /tmp/zs-resume/studies/4151/out/source.sha256)
(cd "$base/zs-gltf4147";sha256sum -c /tmp/zs-resume/studies/4147/out/source.sha256)
w=$(mktemp -d "$TMPDIR/meshfilter4177.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/attrs" "$w/filters" "$w/holdout"
node studies/4158/producer.mjs "$base/zs-meshopt4151" "$w/attrs" > "$w/attributes.json";cmp studies/4158/out/fixture-manifest.json "$w/attributes.json"
node studies/4161/producer.mjs "$base/zs-meshopt4151" "$w/attrs" "$w/attributes.json" "$w/filters" > "$w/filters.json";cmp studies/4161/out/fixture-manifest.json "$w/filters.json"
node studies/4176/producer.mjs "$base/zs-gltf4147" "$base/zs-meshopt4151" "$w/holdout" > "$w/holdout.json";cmp studies/4176/out/holdout-manifest.json "$w/holdout.json"
export ZS4161_FIXTURES="$w/filters" ZS4176_FIXTURES="$w/holdout"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4161/out/candidate.patch)
blob=$(cat studies/4161/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4177/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4177 '^TestBacklogNative(MeshoptQuaternion4177|ExactMeshoptFilters4161)$' producer_guard235_test.go owner_helpers1467_test.go studies/4177/out
