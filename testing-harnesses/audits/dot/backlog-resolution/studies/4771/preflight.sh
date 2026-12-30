#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4717_ROOT="$base/zs-duckdb4717b" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/duckdb4771.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bufio";"bytes";"container/list";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort";"strings";"sync";"unicode/utf8")';for n in 4719 4741 4743 4745 4747 4749 4755 4723 4726 4729 4736 4763 4770;do cat studies/$n/implementation.go.txt;echo;done; } >"$w/duckdb.go"
# Transform isolated copies only; never overwrite individual stage artifacts.
for n in 4751 4760 4764 4767;do mkdir "$w/$n";cp studies/$n/transform.py studies/$n/implementation.go.txt "$w/$n/";python "$w/$n/transform.py" "$w/duckdb.go" --extract;done
cp studies/4771/reference_test.go "$w/"
set +e
(cd "$w";go test -v duckdb.go reference_test.go)>studies/4771/out/preflight.txt 2>studies/4771/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4771/out/preflight.exit;exit "$x"
