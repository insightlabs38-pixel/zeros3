#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3312/out/qualification.exit;then exit 0;fi
test "$(cat studies/3305/out/qualification.exit)" = 0;test "$(cat studies/3308/out/qualification.exit)" = 0
if ! test -f studies/3305/file_reference.parquet;then base64 -d studies/3305/file-reference.b64 > studies/3305/file_reference.parquet;fi
test "$(git hash-object studies/3305/file_reference.parquet)" = fb7e47ae36592a730003dd144835e9b639ff7fac
bash recovery-support/restore-annotated-file3307.sh;bash recovery-support/restore-file-subsets3313.sh
python studies/3312/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3312 '^TestBacklogNativeParquetFileReferences3312$' producer_guard235_test.go owner_helpers1467_test.go studies/3312/out
