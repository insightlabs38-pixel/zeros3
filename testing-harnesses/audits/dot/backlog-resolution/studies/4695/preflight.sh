#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4689_BASE="$base" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/lmdb4695.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort")';cat studies/4691/implementation.go.txt studies/4693/implementation.go.txt; } >"$w/lmdb.go"
python studies/4695/materialize.py "$w/lmdb.go" --extract
cp studies/4695/regression_test.go "$w/";cp studies/4695/large_holdout_test.go "$w/prior_test.go"
set +e
(cd "$w";go test -v lmdb.go regression_test.go prior_test.go)>studies/4695/out/preflight.txt 2>studies/4695/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4695/out/preflight.exit;exit "$x"
