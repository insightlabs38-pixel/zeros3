#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4144_INPUT="$base/zs-fastq4144" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fastq-long4142.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"compress/flate")';cat studies/4142/implementation.go.txt; } > "$w/fastq.go"
cp studies/4142/large_holdout_test.go "$w/"
set +e
(cd "$w";go test -v fastq.go large_holdout_test.go) >studies/4142/out/preflight-long.txt 2>studies/4142/out/preflight-long-error.txt
x=$?;set -e;echo "$x" >studies/4142/out/preflight-long.exit;exit "$x"
