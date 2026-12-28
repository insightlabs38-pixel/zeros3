#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3333/out/qualification.exit;then exit 0;fi
for i in 3317 3326 3328;do if ! test -f studies/$i/out/qualification.exit || test "$(cat studies/$i/out/qualification.exit)" != 0;then echo "Wait for exact qualified $i";exit 0;fi;done
w=$(mktemp -d /tmp/zs-vector3333.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
for i in 3312 3317 3326 3328;do (cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$i/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$i/out/final-engine.txt)";done
bash recovery-support/restore-har3332.sh
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$(cat studies/3328/out/final-engine.txt)" studies/3333 '^TestBacklogExactVectorHAR3333$' owner_helpers1467_test.go studies/3333/out
