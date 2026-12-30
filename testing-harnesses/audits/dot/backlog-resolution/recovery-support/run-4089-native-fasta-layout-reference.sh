#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4089/out/qualification.exit || exit 0
test "$(cat studies/4088/out/reference.exit)" = 0
w=$(mktemp -d "$TMPDIR/fasta4089.XXXXXX");trap 'rm -rf "$w"' EXIT
bash studies/4088/acquire.sh "$base/zs-genomic4088"
python studies/4088/producer.py "$w/input" "$base/zs-genomic4088" >"$w/manifest.json";cmp studies/4089/out/manifest.json "$w/manifest.json"
export ZS4089_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4089 '^TestBacklogNativeFASTALayout4089$' owner_helpers1467_test.go studies/4089/out
