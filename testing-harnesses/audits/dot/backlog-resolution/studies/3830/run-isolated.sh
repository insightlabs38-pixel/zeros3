#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$TMPDIR/mumbling3830-isolated.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3795/native.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3830/native.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3830/out/preflight-engine.txt)"
go build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/zeros3.go" "$w/slice.go" MumblingBitmap,OpenMumblingBitmap,EncodeMumblingBitmap
cp studies/3830/regression_test.go "$w/"
(cd "$w";go test -v slice.go regression_test.go)
