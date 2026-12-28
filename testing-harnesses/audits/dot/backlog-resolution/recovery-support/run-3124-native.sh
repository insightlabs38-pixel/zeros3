#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/3121/out/qualification.exit)" = 0
if ! test -s studies/3124/native.patch;then python studies/3124/materialize.py /tmp/zs-base235/zeros3.go studies/3124/engine.tmp.go;gofmt -w studies/3124/engine.tmp.go;diff -u --label a/zeros3.go /tmp/zs-base235/zeros3.go --label b/zeros3.go studies/3124/engine.tmp.go >studies/3124/native.patch || test "$?" = 1;rm studies/3124/engine.tmp.go;fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3124 '^TestBacklog(NativeFileTreeGeoParquet3124|NativeGeoParquetFooter3121)$' producer_guard235_test.go owner_helpers1467_test.go studies/3124/out >studies/3124/out-launch.txt 2>&1
