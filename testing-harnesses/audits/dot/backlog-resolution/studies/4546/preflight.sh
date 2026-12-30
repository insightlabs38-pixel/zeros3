#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4540_INPUT="$base/zs-ntfs4540" ZS4542_INPUT="$base/zs-ntfs4542" ZS4544_INPUT="$base/zs-ntfs4544" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/ntfs4546.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort";"strings")';cat studies/4546/implementation.go.txt; } >"$w/ntfs.go"
cp studies/4546/regression_test.go "$w/"
set +e
(cd "$w";go test -v ntfs.go regression_test.go) >studies/4546/out/preflight.txt 2>studies/4546/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4546/out/preflight.exit;exit "$x"
