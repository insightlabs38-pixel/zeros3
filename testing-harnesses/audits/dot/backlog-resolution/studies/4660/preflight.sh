#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4650_STREAM=/tmp/zs-btrfs4650.stream GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/btrfs4660.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("context";"crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"io";"math")';cat studies/4652/implementation.go.txt; } >"$w/send.go"
python studies/4660/transform.py "$w/send.go";cp studies/4660/regression_test.go "$w/";cp studies/4652/regression_test.go "$w/prior_test.go";cp studies/4655/regression_test.go "$w/demo_test.go"
set +e
(cd "$w";go test -v send.go regression_test.go prior_test.go demo_test.go)>studies/4660/out/preflight.txt 2>studies/4660/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4660/out/preflight.exit;exit "$x"
