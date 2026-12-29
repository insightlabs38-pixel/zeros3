#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3918/out/qualification.exit || exit 0
w=$(mktemp -d "$TMPDIR/host3918.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/inputs"
python studies/3918/producer.py "$w/inputs" >"$w/producer.json";cmp studies/3918/out/producer.json "$w/producer.json"
export ZS3918_INPUT="$w/inputs"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3918 '^TestBacklogNativeHostExtentImport3918$' owner_helpers1467_test.go studies/3918/out/native
test -z "$(ls -A "$w/inputs")"
echo 0 >studies/3918/out/qualification.exit
