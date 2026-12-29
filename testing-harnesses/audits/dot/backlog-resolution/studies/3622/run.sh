#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/zstd-slice.XXXXXX");trap 'rm -rf "$w"' EXIT
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOCACHE=/tmp/zs-resume/cache GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off
cp /tmp/zs-base235/zeros3.go "$w/full.go"
(cd "$w";patch --fuzz=0 -p1 full.go < /tmp/zs-resume/studies/3573/out/candidate.patch)
test "$(git hash-object "$w/full.go")" = "$(cat studies/3573/out/final-engine.txt)"
(cd "$w";patch --fuzz=0 -p1 full.go < /tmp/zs-resume/studies/3621/native.patch)
"$go" build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/full.go" "$w/slice.go" decodeZstdStream,repZSDefaultLimits >studies/3622/out/extract.txt 2>&1
cp studies/3621/{regression,stock_oracle}_test.go "$w/"
(cd "$w";"$go" test -v slice.go regression_test.go stock_oracle_test.go) >studies/3622/out/panel.txt 2>&1
