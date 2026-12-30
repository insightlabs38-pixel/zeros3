#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4204_FIXTURES="$base/zs-keypages4204" ZS4213_HOLDOUT="$base/zs-keyholdout4213.bin" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/key-scratch4214.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"compress/flate";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"io";"math";"strconv")';cat studies/4204/implementation.go.txt; } > "$w/zeros3.go"
mkdir "$w/m";cp studies/4214/{materialize.py,implementation.go.txt} "$w/m/"
python "$w/m/materialize.py" "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 <m/native.patch)
cp studies/4214/{regression_test.go,stock_oracle_test.go} "$w/"
set +e
(cd "$w";go test -v zeros3.go regression_test.go stock_oracle_test.go) >studies/4214/out/preflight.txt 2>studies/4214/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4214/out/preflight.exit;exit "$x"
