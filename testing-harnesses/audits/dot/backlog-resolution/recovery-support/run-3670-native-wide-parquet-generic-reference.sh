#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3670/out/qualification.exit;then exit 0;fi
w=$(mktemp -d "$TMPDIR/wide3670.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3639/producer.py "$base" >"$w/wide.json" 2>"$w/wide.log";cmp studies/3639/out/producers.json "$w/wide.json"
python studies/3665/producer_mixed.py "$base" >"$w/mixed.json" 2>"$w/mixed.log";cmp studies/3665/out/mixed.json "$w/mixed.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3670 '^TestBacklogWideParquetGeneric3670$' owner_helpers1467_test.go studies/3670/out
