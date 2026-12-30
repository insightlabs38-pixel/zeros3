#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4142_INPUT="$base/zs-fastq4141" ZS4144_INPUT="$base/zs-fastq4144" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fastq-pairref4146.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"compress/flate";"slices")';cat studies/4142/implementation.go.txt; } > "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4145/out/preflight-extracted.patch)
cp studies/4146/regression_test.go "$w/"
set +e
(cd "$w";go test -v zeros3.go regression_test.go -run 'TestBacklogNativeFASTQPairReference4146/(chicken|insect)') >studies/4146/out/panel.txt 2>studies/4146/out/error.txt
x=$?;set -e;echo "$x" >studies/4146/out/qualification.exit;exit "$x"
