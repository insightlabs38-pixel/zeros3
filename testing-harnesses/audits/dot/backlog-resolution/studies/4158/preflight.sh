#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4158_FIXTURES="$base/zs-meshattr4158" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/meshattr-pre4158.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bufio";"bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"sync";"math/bits")';cat studies/4158/implementation.go.txt studies/4158/preflight-stub.go.txt; } > "$w/mesh.go"
cp studies/4158/regression_test.go "$w/"
set +e
(cd "$w";go test -v mesh.go regression_test.go) >studies/4158/out/preflight.txt 2>studies/4158/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4158/out/preflight.exit;exit "$x"
