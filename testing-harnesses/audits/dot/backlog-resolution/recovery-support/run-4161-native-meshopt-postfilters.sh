#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4161/out/qualification.exit || exit 0
test "$(cat studies/4151/out/qualification.exit)" = 0
test "$(cat studies/4161/out/preflight.exit)" = 0
bash studies/4151/acquire.sh "$base/zs-meshopt4151"
(cd "$base/zs-meshopt4151";sha256sum -c /tmp/zs-resume/studies/4151/out/source.sha256)
w=$(mktemp -d "$TMPDIR/meshfilter4161.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/attrs" "$w/filters"
node studies/4158/producer.mjs "$base/zs-meshopt4151" "$w/attrs" >"$w/attributes.json";cmp studies/4158/out/fixture-manifest.json "$w/attributes.json"
node studies/4161/producer.mjs "$base/zs-meshopt4151" "$w/attrs" "$w/attributes.json" "$w/filters" >"$w/filters.json";cmp studies/4161/out/fixture-manifest.json "$w/filters.json";export ZS4161_FIXTURES="$w/filters"
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4161/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4161 '^TestBacklogNativeExactMeshoptFilters4161$' producer_guard235_test.go owner_helpers1467_test.go studies/4161/out
