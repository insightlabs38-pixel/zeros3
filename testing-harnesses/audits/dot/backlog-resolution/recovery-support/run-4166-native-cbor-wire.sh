#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-cbor4165/vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4166/out/qualification.exit || exit 0
test "$(cat studies/4165/out/qualification.exit)" = 0
test "$(cat studies/4166/out/preflight.exit)" = 0
bash studies/4165/oracle.sh "$base/zs-cbor4165";bash studies/4165/acquire.sh "$base/zs-cbor4165"
(cd "$base/zs-cbor4165";sha256sum -c /tmp/zs-resume/studies/4165/out/source.sha256)
bash studies/4147/acquire.sh "$base/zs-gltf4147"
w=$(mktemp -d "$TMPDIR/cbor4166.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4165/producer.py "$base/zs-cbor4165" "$base/zs-gltf4147" "$w" >"$w/manifest.json";cmp studies/4165/out/fixture-manifest.json "$w/manifest.json";export ZS4165_FIXTURES="$w"
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4166/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4166 '^TestBacklogNativeCBORWire4166$' producer_guard235_test.go owner_helpers1467_test.go studies/4166/out
