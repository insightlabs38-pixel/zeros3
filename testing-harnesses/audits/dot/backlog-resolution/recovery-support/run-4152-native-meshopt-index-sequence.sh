#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" 
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4152/out/qualification.exit || exit 0
test "$(cat studies/4151/out/qualification.exit)" = 0
test "$(cat studies/4152/out/preflight.exit)" = 0
bash studies/4151/acquire.sh "$base/zs-meshopt4151"
(cd "$base/zs-meshopt4151";sha256sum -c /tmp/zs-resume/studies/4151/out/source.sha256)
w=$(mktemp -d "$TMPDIR/meshseq4152.XXXXXX");trap 'rm -rf "$w"' EXIT
node studies/4152/producer.mjs "$base/zs-meshopt4151" "$w" >"$w/manifest.json";cmp studies/4152/out/fixture-manifest.json "$w/manifest.json";export ZS4152_FIXTURES="$w"
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4152/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4152 '^TestBacklogNativeMeshoptIndexSequence4152$' producer_guard235_test.go owner_helpers1467_test.go studies/4152/out
