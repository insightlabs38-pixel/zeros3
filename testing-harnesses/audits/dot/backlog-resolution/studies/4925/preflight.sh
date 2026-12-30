#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4919_ROOT="$base/zs-pg4919" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4925.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort")';cat studies/4794/implementation.go.txt studies/4795/implementation.go.txt studies/4799/implementation.go.txt <(sed '/^func BuildPostgresExternalSparseVectorProof(/,$d' studies/4917/implementation.go.txt) studies/4924/proof.go.txt studies/4918/implementation.go.txt studies/4924/implementation.go.txt; } >"$w/pg.go"
cp studies/4925/regression_test.go "$w/"
set +e
(cd "$w";go test -v pg.go regression_test.go)>studies/4925/out/preflight.txt 2>studies/4925/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4925/out/preflight.exit;exit "$x"
