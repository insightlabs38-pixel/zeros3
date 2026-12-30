#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" ZS4216_INPUT="$base/zs-las4216" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/lasocc-pre4229.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"slices";"sync")';cat studies/4217/implementation.go.txt studies/4224/implementation.go.txt studies/4166/preflight-stub.go.txt; } > "$w/zeros3.go"
mkdir "$w/m";cp studies/4229/{materialize.py,implementation.go.txt} "$w/m/"
python "$w/m/materialize.py" "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 <m/native.patch)
cp studies/4229/regression_test.go "$w/"
set +e
(cd "$w";go test -v zeros3.go regression_test.go) >studies/4229/out/preflight.txt 2>studies/4229/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4229/out/preflight.exit;exit "$x"
