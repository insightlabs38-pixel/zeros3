#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4133_INPUT="$base/zs-fasta4133" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/grouped-pre4154.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bufio";"bytes";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary";"encoding/json";"sync";"sort";"unicode/utf8")';for n in 4114 4115 4119 4129;do cat studies/$n/implementation.go.txt;done; } > "$w/zeros3.go"
mkdir "$w/compact" "$w/group";cp studies/4136/{materialize.py,implementation.go.txt} "$w/compact/";cp studies/4154/{materialize.py,implementation.go.txt} "$w/group/"
python "$w/compact/materialize.py" "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 <compact/native.patch)
python "$w/group/materialize.py" "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 <group/native.patch)
cat studies/4154/preflight-stub.go.txt >> "$w/zeros3.go"
cp studies/4154/preflight-test.go.txt "$w/fixture_test.go"
set +e
(cd "$w";go test -v zeros3.go fixture_test.go) >studies/4154/out/preflight.txt 2>studies/4154/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4154/out/preflight.exit;exit "$x"
