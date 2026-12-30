#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4188_INPUT="$base/zs-fits4188" ZS4275_INPUT="$base/zs-hcomp4275" ZS4277_INPUT="$base/zs-hcomp4277" ZS4278_INPUT="$base/zs-hcomp4278" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fits-pre4279.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"io";"math";"encoding/binary")';cat studies/4279/implementation.go.txt; } > "$w/rice.go"
cp studies/4279/regression_test.go "$w/"
set +e
(cd "$w";go test -v rice.go regression_test.go) >studies/4279/out/preflight.txt 2>studies/4279/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4279/out/preflight.exit;exit "$x"
