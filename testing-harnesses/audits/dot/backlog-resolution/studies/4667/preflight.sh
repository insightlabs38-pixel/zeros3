#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4662_INPUT="$base/zs-zfs4662" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/zfs4667.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io")';cat studies/4667/implementation.go.txt; } >"$w/send.go"
cp studies/4667/regression_test.go "$w/"
set +e
(cd "$w";go test -v send.go regression_test.go)>studies/4667/out/preflight.txt 2>studies/4667/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4667/out/preflight.exit;exit "$x"
