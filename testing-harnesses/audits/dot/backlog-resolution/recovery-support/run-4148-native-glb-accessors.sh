#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4147_INPUT="$base/zs-gltf4147" ZS4148_FIXTURES="$base/zs-gltf4148"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4148/out/qualification.exit || exit 0
test "$(cat studies/4147/out/qualification.exit)" = 0
test "$(cat studies/4148/out/preflight.exit)" = 0
bash studies/4147/acquire.sh "$ZS4147_INPUT"
(cd "$ZS4147_INPUT";sha256sum -c /tmp/zs-resume/studies/4147/out/source.sha256)
w=$(mktemp -d "$TMPDIR/glb4148.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4148/fixtures.py "$ZS4147_INPUT" "$w" >"$w/fixture.json";cmp studies/4148/out/fixture-manifest.json "$w/fixture.json";export ZS4148_FIXTURES="$w"
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4148/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4148 '^TestBacklogNativeGLBAccessor4148$|^TestBacklogNativeGLBSparseScale4148$' producer_guard235_test.go owner_helpers1467_test.go studies/4148/out
