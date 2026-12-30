#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4661_ZLIB_ONLY=1 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/btrfs4661.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("context";"crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"io";"math";"bytes";"compress/zlib")';cat studies/4652/implementation.go.txt; } >"$w/send.go"
python studies/4660/transform.py "$w/send.go";cat studies/4661/implementation.go.txt >>"$w/send.go"
cat >>"$w/send.go" <<'STUB'
type repZSLimits struct{}
type repZSframeHdr struct{hasFCS bool;fcs uint64}
func repZSDefaultLimits()repZSLimits{panic("Zstd excluded")}
func repZSfhdLen(byte)int{panic("Zstd excluded")}
func repZSparseFrameHeader([]byte,repZSLimits)(*repZSframeHdr,error){panic("Zstd excluded")}
func imgZstdFrame([]byte)(int,error){panic("Zstd excluded")}
func arrayUnzstd([]byte,int64)([]byte,error){panic("Zstd excluded")}
STUB
cp studies/4661/regression_test.go "$w/"
set +e
(cd "$w";go test -v send.go regression_test.go)>studies/4661/out/preflight.txt 2>studies/4661/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4661/out/preflight.exit;exit "$x"
