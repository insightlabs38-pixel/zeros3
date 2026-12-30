#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4553_INPUT="$base/zs-fs4553" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/apfs4562.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort";"strings";"unicode/utf8")';cat studies/{4561,4562}/implementation.go.txt; } >"$w/apfs.go"
cp studies/4562/regression_test.go "$w/";cp studies/4561/regression_test.go "$w/checkpoint_test.go"
set +e
(cd "$w";go test -v apfs.go regression_test.go checkpoint_test.go) >studies/4562/out/preflight.txt 2>studies/4562/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4562/out/preflight.exit;exit "$x"
