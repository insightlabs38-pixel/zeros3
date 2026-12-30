#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4160/out/qualification.exit || exit 0
test "$(cat studies/4159/out/qualification.exit)" = 0
test "$(cat studies/4160/out/preflight.exit)" = 0
bash studies/4151/acquire.sh "$base/zs-meshopt4151"
(cd "$base/zs-meshopt4151";sha256sum -c /tmp/zs-resume/studies/4151/out/source.sha256)
w=$(mktemp -d "$TMPDIR/meshrecipe4160.XXXXXX");trap 'rm -rf "$w"' EXIT
node studies/4158/producer.mjs "$base/zs-meshopt4151" "$w" >"$w/manifest.json";cmp studies/4158/out/fixture-manifest.json "$w/manifest.json";export ZS4158_FIXTURES="$w"
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4160/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4160 '^TestBacklogNativeMeshoptAttributeRecipe4160$' producer_guard235_test.go owner_helpers1467_test.go studies/4160/out
