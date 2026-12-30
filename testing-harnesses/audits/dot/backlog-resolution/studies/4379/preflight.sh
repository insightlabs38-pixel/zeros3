#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4374_INPUT="$base/zs-grib4374" ZS4381_INPUT="$base/zs-grib4381" ZS4389_INPUT="$base/zs-grib4389" ZS4402_INPUT="$base/zs-grib4402" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/grib-simple4379.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"math";"encoding/binary")';cat studies/4379/implementation.go.txt; } > "$w/grib.go"
cp studies/4379/regression_test.go "$w/"
set +e
(cd "$w";go test -v grib.go regression_test.go) >studies/4379/out/preflight.txt 2>studies/4379/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4379/out/preflight.exit;exit "$x"
