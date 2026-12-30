#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4374_INPUT="$base/zs-grib4374" ZS4381_INPUT="$base/zs-grib4381" ZS4383_INPUT="$base/zs-grib4383" ZS4386_INPUT="$base/zs-grib4386" ZS4391_INPUT="$base/zs-grib4391" ZS4402_INPUT="$base/zs-grib4402" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/grib-complex4385.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"io";"math";"encoding/binary")';cat studies/4385/implementation.go.txt; } > "$w/grib.go"
cp studies/4385/regression_test.go "$w/"
set +e
(cd "$w";go test -v grib.go regression_test.go) >studies/4385/out/preflight.txt 2>studies/4385/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4385/out/preflight.exit;exit "$x"
