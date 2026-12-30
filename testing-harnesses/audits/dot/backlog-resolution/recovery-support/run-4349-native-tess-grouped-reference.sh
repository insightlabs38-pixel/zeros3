#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 ZS4252_INPUT="$base/zs-fits4252"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4349/out/qualification.exit || exit 0
w=$(mktemp -d "$TMPDIR/tess4349.XXXXXX");trap 'rm -rf "$w"' EXIT
bash studies/4252/acquire.sh "$ZS4252_INPUT" > "$w/source.sha";cmp studies/4252/out/source.sha256 "$w/source.sha"
ZS4348_OUTPUT="$w/reference.json" bash studies/4348/preflight.sh > "$w/reference.log";cmp studies/4348/out/result.json "$w/reference.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4349 '^TestBacklogNativeFITSTESSBatch4349$' owner_helpers1467_test.go studies/4349/out
