#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=4
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4906/out/reference.exit || exit 0
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
w=$(mktemp -d "$TMPDIR/pg4906.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4905_ROOT="$w/input";python studies/4905/restore.py "$ZS4905_ROOT"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";cp studies/4906/reference_test.go "$w/";cp owner_helpers1467_test.go "$w/owner_helpers_test.go"
set +e
(cd "$w";go test -v -run '^TestPgvectorZarrNative4906$' zeros3.go reference_test.go owner_helpers_test.go)>studies/4906/out/reference.txt 2>studies/4906/out/reference-error.txt
x=$?;set -e;echo "$x" >studies/4906/out/reference.exit;exit "$x"
