#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4878_ROOT="$base/zs-pg4878" ZS4881_ROOT="$base/zs-pg4881" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4897.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort";"container/heap")';cat studies/4794/implementation.go.txt studies/4795/implementation.go.txt studies/4854/implementation.go.txt; } >"$w/zeros3.go"
cat studies/4877/implementation.go.txt studies/4880/implementation.go.txt studies/4895/implementation.go.txt studies/4897/implementation.go.txt >> "$w/zeros3.go";cp studies/4897/regression_test.go "$w/"
set +e
(cd "$w";go test -v zeros3.go regression_test.go)>studies/4897/out/preflight.txt 2>studies/4897/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4897/out/preflight.exit;exit "$x"
