#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$TMPDIR/region3858.XXXXXX");trap 'rm -rf "$w"' EXIT
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
go build -o "$w/extract" studies/3622/extract.go
"$w/extract" /tmp/zs-base235/zeros3.go "$w/slice.go" newRSIndex,rsDefaultParams
python studies/3858/control.py "$w/slice.go"
cp studies/3858/regression_test.go "$w/"
(cd "$w";go test -v slice.go regression_test.go)
