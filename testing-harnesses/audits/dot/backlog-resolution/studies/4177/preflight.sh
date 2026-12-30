#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4161_FIXTURES="$base/zs-meshfilter4161" ZS4176_FIXTURES="$base/zs-meshfilter4176" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/meshfilter-pre4177.XXXXXX");trap 'rm -rf "$w"' EXIT
cp studies/4161/implementation.go.txt "$w/candidate";patch "$w/candidate" < studies/4177/preflight.patch
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"math";"math/bits";"encoding/binary")';cat "$w/candidate"; } > "$w/mesh.go"
cp studies/4177/{regression_test.go,large_holdout_test.go} "$w/"
set +e
(cd "$w";go test -v mesh.go regression_test.go large_holdout_test.go) >studies/4177/out/preflight.txt 2>studies/4177/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4177/out/preflight.exit;exit "$x"
