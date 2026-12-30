#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4165_FIXTURES="$base/zs-cbor4165/generated" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/cbor-pre4169.XXXXXX");trap 'rm -rf "$w"' EXIT
cp studies/4166/implementation.go.txt "$w/candidate"
patch "$w/candidate" < studies/4168/preflight.patch
patch "$w/candidate" < studies/4169/preflight.patch
{ echo 'package main';echo 'import("bufio";"bytes";"context";"crypto/sha256";"fmt";"io";"math";"unicode/utf8";"sync")';cat "$w/candidate" studies/4166/preflight-stub.go.txt; } > "$w/mesh.go"
cp studies/4166/regression_test.go "$w/previous_test.go";cp studies/4168/regression_test.go "$w/roots_test.go";cp studies/4169/regression_test.go "$w/"
set +e
(cd "$w";go test -v mesh.go previous_test.go roots_test.go regression_test.go) >studies/4169/out/preflight.txt 2>studies/4169/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4169/out/preflight.exit;exit "$x"
