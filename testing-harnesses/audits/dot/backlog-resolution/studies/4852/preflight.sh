#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4849_ROOT="$base/zs-pg4849b" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4852.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"hash/crc32")';cat studies/4794/implementation.go.txt studies/4824/implementation.go.txt; } >"$w/zeros3.go"
cp studies/4851/transform.py "$w/";python "$w/transform.py" "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 <native.patch)
cp studies/4852/reference_test.go "$w/"
set +e
(cd "$w";go test -v zeros3.go reference_test.go)>studies/4852/out/preflight.txt 2>studies/4852/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4852/out/preflight.exit;exit "$x"
