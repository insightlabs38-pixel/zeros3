#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4158_FIXTURES="$base/zs-meshattr4158" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/meshrecipebatch-pre4210.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bufio";"bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"math/bits";"sort";"sync")';cat studies/4160/implementation.go.txt; } > "$w/zeros3.go"
mkdir "$w/materialize";cp studies/4163/{materialize.py,implementation.go.txt} "$w/materialize/"
python "$w/materialize/materialize.py" "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 <materialize/native.patch)
cat studies/4210/implementation.go.txt studies/4163/preflight-stub.go.txt >> "$w/zeros3.go"
echo 'func(*Store)sealSegments(){}' >> "$w/zeros3.go"
# Extracted adapter has no durable reopen: keep the same memory store only in this preflight.
sed '/s, e = OpenStore(dir)/d' studies/4210/regression_test.go > "$w/fixture_test.go"
set +e
(cd "$w";go test -v zeros3.go fixture_test.go) >studies/4210/out/preflight.txt 2>studies/4210/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4210/out/preflight.exit;exit "$x"
