#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4204_FIXTURES="$base/zs-keypages4204" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/keycodec4213.XXXXXX");trap 'rm -rf "$w"' EXIT
go build -o "$w/producer" studies/4213/producer.go
export ZS4213_HOLDOUT="$w/holdout.bin";"$w/producer" /tmp/zs-base235/zeros3.go "$ZS4213_HOLDOUT" >"$w/manifest.json";cmp studies/4213/out/fixture-manifest.json "$w/manifest.json"
{ echo 'package main';echo 'import("bytes";"compress/flate";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"io";"math";"strconv")';cat studies/4204/implementation.go.txt; } > "$w/key.go"
cp studies/4213/regression_test.go "$w/"
set +e
(cd "$w";go test -v key.go regression_test.go) >studies/4213/out/result.txt 2>studies/4213/out/error.txt
x=$?;set -e;echo "$x" >studies/4213/out/qualification.exit;exit "$x"
