#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4325_INPUT="$base/zs-mseed4325" ZS4354_INPUT="$base/zs-mseed4354" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/mseed-pre4361.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"math";"encoding/binary";"encoding/json";"io";"hash/crc32";"math/big";"time";"sort")';cat studies/4329/implementation.go.txt studies/4332/implementation.go.txt studies/4347/implementation.go.txt; } > "$w/zeros3.go"
python studies/4361/materialize.py "$w/zeros3.go";cp studies/4361/native.patch studies/4361/out/extracted.patch;(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4361/out/extracted.patch);rm studies/4361/native.patch
cp studies/4361/regression_test.go "$w/"
set +e
(cd "$w";go test -v zeros3.go regression_test.go) >studies/4361/out/preflight.txt 2>studies/4361/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4361/out/preflight.exit;exit "$x"
