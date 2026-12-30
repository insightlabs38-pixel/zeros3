#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4426_INPUT="$base/zs-j2k4426" ZS4428_INPUT="$base/zs-j2k4428" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/j2k-preview4440.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"hash";"sync";"encoding/binary";"bufio")';cat studies/4429/implementation.go.txt studies/4436/implementation.go.txt studies/4179/preflight-stub.go.txt; } > "$w/j2k.go"
python studies/4438/materialize.py "$w/j2k.go"
(cd "$w";patch --fuzz=0 j2k.go </tmp/zs-resume/studies/4438/native.patch)
python studies/4440/materialize.py "$w/j2k.go"
(cd "$w";patch --fuzz=0 j2k.go </tmp/zs-resume/studies/4440/native.patch)
cp studies/4440/regression_test.go studies/4440/large_holdout_test.go "$w/"
set +e
(cd "$w";go test -v j2k.go regression_test.go large_holdout_test.go) >studies/4440/out/preflight.txt 2>studies/4440/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4440/out/preflight.exit;exit "$x"
