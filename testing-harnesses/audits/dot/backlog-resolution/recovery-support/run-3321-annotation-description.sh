#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3321/out/qualification.exit;then exit 0;fi
bash recovery-support/restore-fashion3319.sh;bash recovery-support/restore-recall-source-20261228T2220.sh
for n in v1 v2;do p=studies/3316/finite_vector_$n.parquet;if ! test -f "$p";then base64 -d "$p.b64" > "$p";fi;done
if ! test -f studies/3305/file_reference.parquet;then base64 -d studies/3305/file-reference.b64 > studies/3305/file_reference.parquet;fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3321 '^TestBacklogNativeParquetAnnotationDescription3321$' producer_guard235_test.go owner_helpers1467_test.go studies/3321/out
