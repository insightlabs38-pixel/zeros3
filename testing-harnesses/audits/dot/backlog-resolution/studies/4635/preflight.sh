#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4630_INPUT="$base/zs-btrfs4630" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 ZS4635_ZLIB_ONLY=1
w=$(mktemp -d "$TMPDIR/btrfs4635.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"io";"math";"sort";"compress/zlib")';cat studies/4633/implementation.go.txt studies/4635/implementation.go.txt;echo 'func imgZstdFrame([]byte)(int,error){panic("Zstd excluded from extracted preflight")};func arrayUnzstd([]byte,int64)([]byte,error){panic("Zstd excluded from extracted preflight")}'; } >"$w/btrfs.go"
cp studies/4635/regression_test.go "$w/"
set +e
(cd "$w";go test -v btrfs.go regression_test.go)>studies/4635/out/preflight.txt 2>studies/4635/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4635/out/preflight.exit;exit "$x"
