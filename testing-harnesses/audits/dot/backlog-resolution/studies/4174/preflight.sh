#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/composite-pre4174.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"encoding/binary";"encoding/json";"fmt";"io";"math";"unicode/utf8")';sed -n '/^type CompositeByteSource struct {/,/^type compositeByteExtent struct {/p' studies/4125/implementation.go.txt|sed '$d';echo 'type FASTAFileViewLimits struct{}';cat studies/4174/implementation.go.txt; } > "$w/codec.go"
cp studies/4174/codec_test.go.txt "$w/codec_test.go"
set +e
(cd "$w";go test -v codec.go codec_test.go) > studies/4174/out/preflight.txt 2>studies/4174/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4174/out/preflight.exit;exit "$x"
