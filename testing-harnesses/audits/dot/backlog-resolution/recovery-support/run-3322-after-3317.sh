#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3322/out/qualification.exit;then exit 0;fi
test "$(cat studies/3317/out/qualification.exit)" = 0
w=$(mktemp -d /tmp/zs-vector3322.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3312/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = 62824bb736356e03f0631383ab2d3b884192ee3e
(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3317/out/candidate.patch);blob=d47322dd87a93a237b575c5c0c502285c701cca6;test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-fashion3319.sh
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3322 '^TestBacklogParquetFiniteVectorBatchSearch3322$' owner_helpers1467_test.go studies/3322/out
