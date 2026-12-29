#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/pq-work3731.XXXXXX");trap 'rm -rf "$w"' EXIT
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOCACHE=/tmp/zs-resume/cache GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
"$go" build -o "$w/extract" studies/3622/extract.go
"$w/extract" /tmp/zs-base235/zeros3.go "$w/slice.go" repPQOpen,repStructuredParquetLimits,repPQPage
python studies/3728/instrument.py "$w/slice.go"
cp studies/3731/regression_test.go "$w/"
(cd "$w";"$go" test -v slice.go regression_test.go)
