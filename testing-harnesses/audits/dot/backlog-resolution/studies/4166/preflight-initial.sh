#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4166_FIXTURES="$base/zs-cbor4165/generated" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/cbor-pre4166.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bufio";"bytes";"context";"crypto/sha256";"fmt";"io";"math";"unicode/utf8";"sync")';cat studies/4166/implementation.go.txt studies/4166/preflight-stub.go.txt; } > "$w/mesh.go"
cp studies/4166/regression_test.go "$w/"
set +e
(cd "$w";go test -v mesh.go regression_test.go) >studies/4166/out/preflight.txt 2>studies/4166/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4166/out/preflight.exit;exit "$x"
