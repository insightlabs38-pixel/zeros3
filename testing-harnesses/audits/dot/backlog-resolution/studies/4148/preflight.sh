#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4147_INPUT="$base/zs-gltf4147" ZS4148_FIXTURES="$base/zs-gltf4148" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/glb-preflight4148.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"encoding/json";"sort";"strings";"sync";"unicode/utf8")';cat studies/4148/implementation.go.txt studies/4148/preflight-stub.go.txt; } > "$w/glb.go"
cp studies/4148/regression_test.go "$w/"
set +e
(cd "$w";go test -v glb.go regression_test.go) >studies/4148/out/preflight.txt 2>studies/4148/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4148/out/preflight.exit;exit "$x"
