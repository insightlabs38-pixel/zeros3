#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4325_INPUT="$base/zs-mseed4325" ZS4334_INPUT="$base/zs-mseed4334" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/jls-pre4335.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"math";"encoding/binary";"encoding/json";"io";"hash/crc32")';cat studies/4329/implementation.go.txt studies/4330/implementation.go.txt studies/4335/implementation.go.txt; } > "$w/codec.go"
cp studies/4335/regression_test.go "$w/"
set +e
(cd "$w";go test -v codec.go regression_test.go) >studies/4335/out/preflight.txt 2>studies/4335/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4335/out/preflight.exit;exit "$x"
