#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
test ! -f studies/4958/HOLD.md || exit 0
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4958/out/reference.exit || exit 0
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
w=$(mktemp -d "$TMPDIR/lz44958.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4958_ROOT="$w/input";python studies/4958/producer.py "$ZS4958_ROOT" >"$w/producers.json";cmp studies/4958/out/producers.json "$w/producers.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";python studies/4958/instrument.py "$w/zeros3.go";cp studies/4958/reference_test.go "$w/"
set +e
(cd "$w";go test -v -run '^TestBacklogParquetLZ4Cold4958$' zeros3.go reference_test.go)>studies/4958/out/reference.txt 2>studies/4958/out/reference-error.txt
x=$?;set -e;echo "$x" >studies/4958/out/reference.exit;exit "$x"
