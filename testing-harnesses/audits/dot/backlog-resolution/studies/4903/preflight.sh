#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4898_ROOT="$base/zs-pg4898" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4903.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort";"container/heap")';for n in 4794 4795 4854 4877 4880 4884 4886 4891 4893 4895 4897;do cat studies/$n/implementation.go.txt;done; } >"$w/pg.go"
cp studies/4903/reference_test.go "$w/"
set +e
(cd "$w";go test -v pg.go reference_test.go)>studies/4903/out/preflight.txt 2>studies/4903/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4903/out/preflight.exit;exit "$x"
