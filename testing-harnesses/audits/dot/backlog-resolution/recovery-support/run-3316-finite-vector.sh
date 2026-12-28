#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3316/out/qualification.exit;then exit 0;fi
for n in v1 v2;do p=studies/3316/finite_vector_$n.parquet;if ! test -f "$p";then base64 -d "$p.b64" > "$p";fi;done
test "$(git hash-object studies/3316/finite_vector_v1.parquet)" = 1cee3b5f9a6fcd649927ba9e7661975e2441f834
test "$(git hash-object studies/3316/finite_vector_v2.parquet)" = ed46c502cce2c2251d8435c521a1d02fd58430a5
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3316 '^TestBacklogOfficialFiniteVector3316$' owner_helpers1467_test.go studies/3316/out
python studies/3316/external-check.py studies/3316/native-outputs > studies/3316/out/native-external.json 2>studies/3316/out/native-external.stderr;echo $? > studies/3316/out/native-external.exit
