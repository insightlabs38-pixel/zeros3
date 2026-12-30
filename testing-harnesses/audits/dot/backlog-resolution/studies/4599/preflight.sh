#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4583_INPUT="$base/zs-hfs4583" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/udif4599.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"compress/zlib";"container/list";"context";"crypto/sha256";"encoding/base64";"encoding/binary";"encoding/xml";"fmt";"hash";"hash/crc32";"io";"math";"sort";"strings";"sync")';cat studies/4596/implementation.go.txt studies/4598/implementation.go.txt studies/4586/implementation.go.txt; } >"$w/udif.go"
cp studies/4599/regression_test.go "$w/"
set +e
(cd "$w";go test -v udif.go regression_test.go)>studies/4599/out/preflight.txt 2>studies/4599/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4599/out/preflight.exit;exit "$x"
