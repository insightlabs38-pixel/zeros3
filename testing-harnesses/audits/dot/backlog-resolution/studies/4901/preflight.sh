#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4898_ROOT="$base/zs-pg4898" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4901.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort")';cat studies/4794/implementation.go.txt studies/4795/implementation.go.txt studies/4854/implementation.go.txt studies/4877/implementation.go.txt studies/4880/implementation.go.txt studies/4884/implementation.go.txt; } >"$w/zeros3.go"
cp studies/4901/{hnsw_test.go,ivf_test.go} "$w/"
set +e
(cd "$w";go test -v zeros3.go hnsw_test.go ivf_test.go)>studies/4901/out/preflight.txt 2>studies/4901/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4901/out/preflight.exit;exit "$x"
