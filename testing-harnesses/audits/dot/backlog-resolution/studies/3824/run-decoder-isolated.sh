#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$TMPDIR/xz3824-isolated.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3696/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3775/native.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3824/native.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3824/out/preflight-engine.txt)"
go build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/zeros3.go" "$w/slice.go" DecodeXZConcatenated,DecodeXZSingleStream,planXZStreams
cp studies/3824/{regression_test.go,large_holdout_test.go,stock_oracle_test.go} "$w/"
(cd "$w";go test -v slice.go regression_test.go large_holdout_test.go stock_oracle_test.go)
