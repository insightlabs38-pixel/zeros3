#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4630_INPUT="$base/zs-btrfs4630" ZS4636_INPUT="$base/zs-btrfs4636" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 ZS4649_RAW_ONLY=1 ZS4635_ZLIB_ONLY=1
w=$(mktemp -d "$TMPDIR/btrfs4649.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"io";"math";"sort";"compress/zlib")';cat studies/4633/implementation.go.txt studies/4635/implementation.go.txt;echo 'func imgZstdFrame([]byte)(int,error){panic("Zstd excluded from extracted preflight")};func arrayUnzstd([]byte,int64)([]byte,error){panic("Zstd excluded from extracted preflight")}'; } >"$w/btrfs.go"
python studies/4639/transform.py "$w/btrfs.go";python studies/4649/transform.py "$w/btrfs.go"
cp studies/4649/regression_test.go "$w/";cp studies/4635/regression_test.go "$w/prior_test.go"
set +e
(cd "$w";go test -v btrfs.go regression_test.go prior_test.go)>studies/4649/out/preflight.txt 2>studies/4649/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4649/out/preflight.exit;exit "$x"
