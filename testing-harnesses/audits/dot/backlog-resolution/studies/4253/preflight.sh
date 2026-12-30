#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4178_FIXTURES="$base/zs-fits4178" ZS4180_FIXTURES="$base/zs-fits4180" ZS4247_INPUT="$base/zs-fits4247" ZS4252_INPUT="$base/zs-fits4252" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fitstess-pre4253.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"math/big";"hash";"sort";"strconv";"strings";"sync";"encoding/binary")';cat studies/4179/implementation.go.txt studies/4181/implementation.go.txt studies/4248/implementation.go.txt studies/4253/implementation.go.txt studies/4179/preflight-stub.go.txt; } > "$w/fits.go"
cp studies/4253/regression_test.go "$w/"
set +e
(cd "$w";go test -v fits.go regression_test.go) >studies/4253/out/preflight.txt 2>studies/4253/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4253/out/preflight.exit;exit "$x"
