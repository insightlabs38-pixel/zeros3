#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4703_ROOT="$base/zs-leveldb4703" ZS4707_ROOT="$base/zs-leveldb4707b" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/leveldb4709.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("context";"crypto/sha256";"encoding/binary";"fmt";"io";"hash/crc32";"bufio";"math";"strings";"strconv";"sort")';cat studies/4705/implementation.go.txt studies/4706/implementation.go.txt studies/4709/implementation.go.txt; } >"$w/leveldb.go"
cp studies/4709/regression_test.go "$w/";cp studies/4706/regression_test.go "$w/prior_test.go";cp studies/4705/regression_test.go "$w/framing_test.go"
set +e
(cd "$w";go test -v leveldb.go regression_test.go prior_test.go framing_test.go)>studies/4709/out/preflight.txt 2>studies/4709/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4709/out/preflight.exit;exit "$x"
