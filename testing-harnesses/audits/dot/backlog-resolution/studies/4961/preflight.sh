#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4583_INPUT="$base/zs-hfs4583" ZS4597_INPUT="$base/zs-udif4597" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/udif4961.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"compress/zlib";"container/list";"context";"crypto/sha256";"encoding/base64";"encoding/binary";"encoding/xml";"fmt";"hash";"hash/crc32";"io";"math";"sort";"strings";"sync")';cat studies/4961/directory.go.txt studies/4961/view.go.txt; } >"$w/udif.go"
cp studies/4961/{regression_test.go,stock_oracle_test.go,large_holdout_test.go} "$w/"
set +e
(cd "$w";go test -v udif.go regression_test.go stock_oracle_test.go large_holdout_test.go)>studies/4961/out/preflight.txt 2>studies/4961/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4961/out/preflight.exit;exit "$x"
