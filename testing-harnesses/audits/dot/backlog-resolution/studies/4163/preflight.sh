#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4158_FIXTURES="$base/zs-meshattr4158" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/meshrecipeview-pre4163.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bufio";"bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"math/bits";"sort";"sync")';cat studies/4160/implementation.go.txt; } > "$w/zeros3.go"
mkdir "$w/materialize";cp studies/4163/{materialize.py,implementation.go.txt} "$w/materialize/"
python "$w/materialize/materialize.py" "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 <materialize/native.patch)
cat studies/4163/preflight-stub.go.txt >> "$w/zeros3.go"
cp studies/4163/preflight-test.go.txt "$w/fixture_test.go"
set +e
(cd "$w";go test -v zeros3.go fixture_test.go) >studies/4163/out/preflight.txt 2>studies/4163/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4163/out/preflight.exit;exit "$x"
