#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3305/out/qualification.exit;then exit 0;fi
if ! test -f studies/3305/file_reference.parquet;then base64 -d studies/3305/file-reference.b64 > studies/3305/file_reference.parquet;fi
test "$(git hash-object studies/3305/file_reference.parquet)" = fb7e47ae36592a730003dd144835e9b639ff7fac
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3305 '^TestBacklogActualAnnotatedParquetFile3305$' owner_helpers1467_test.go studies/3305/out
python studies/3305/external-check.py studies/3305/native-outputs > studies/3305/out/native-external.json 2>studies/3305/out/native-external.stderr;echo $? > studies/3305/out/native-external.exit
