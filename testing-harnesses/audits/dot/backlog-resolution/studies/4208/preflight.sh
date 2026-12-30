#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4143_INPUT="$base/zs-fastq4141" ZS4144_INPUT="$base/zs-fastq4144" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fastq-pre4208.XXXXXX");trap 'rm -rf "$w"' EXIT
cp studies/4143/implementation.go.txt "$w/candidate";patch "$w/candidate" < studies/4197/preflight.patch
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"compress/flate";"bufio";"encoding/json";"sort";"sync")';cat studies/4142/implementation.go.txt "$w/candidate" studies/4208/implementation.go.txt studies/4166/preflight-stub.go.txt; } > "$w/fastq.go"
cp studies/4208/regression_test.go "$w/"
set +e
(cd "$w";go test -v fastq.go regression_test.go) > studies/4208/out/preflight.txt 2>studies/4208/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4208/out/preflight.exit;exit "$x"
