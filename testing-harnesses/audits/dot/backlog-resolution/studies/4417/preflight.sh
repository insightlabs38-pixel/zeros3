#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4407_INPUT="$base/zs-grib4407" ZS4412_INPUT="$base/zs-aec4412" ZS4415_INPUT="$base/zs-aec4415" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/aec-profile4417.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"math";"encoding/binary")';cat studies/4414/implementation.go.txt; } > "$w/aec.go"
python studies/4417/materialize.py "$w/aec.go"
(cd "$w";patch --fuzz=0 aec.go </tmp/zs-resume/studies/4417/native.patch)
cp studies/4417/regression_test.go "$w/"
set +e
(cd "$w";go test -v aec.go regression_test.go) >studies/4417/out/preflight.txt 2>studies/4417/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4417/out/preflight.exit;exit "$x"
