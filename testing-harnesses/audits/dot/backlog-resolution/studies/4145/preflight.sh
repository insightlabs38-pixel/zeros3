#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4142_INPUT="$base/zs-fastq4141" ZS4144_INPUT="$base/zs-fastq4144" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fastq-pair4145.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"compress/flate";"slices")';cat studies/4142/implementation.go.txt; } > "$w/fastq.go"
python studies/4145/materialize.py "$w/fastq.go"
(cd "$w";cp fastq.go zeros3.go;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4145/native.patch;mv zeros3.go fastq.go)
# The native patch is generated against the actual owner parent after 4142;
# this extracted-only preflight patch remains a separate artifact.
mv studies/4145/native.patch studies/4145/out/preflight-extracted.patch
cp studies/4145/regression_test.go "$w/"
set +e
(cd "$w";go test -v fastq.go regression_test.go) >studies/4145/out/preflight.txt 2>studies/4145/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4145/out/preflight.exit;exit "$x"
