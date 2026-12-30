#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4662_INPUT="$base/zs-zfs4662" ZS4675_SIMPLE_ONLY=1 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/zfs4675.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("context";"crypto/sha256";"encoding/binary";"fmt";"io";"bytes";"compress/zlib";"math")';cat studies/4667/implementation.go.txt studies/4675/implementation.go.txt; } >"$w/send.go"
cat >>"$w/send.go" <<'STUB'
type hcLz4z3Limits struct{MaxDecoded int}
type hcLz4z3Seq struct{}
func hcLz4z3Decode([]byte,int,hcLz4z3Limits)([]byte,[]hcLz4z3Seq,error){panic("LZ4 excluded")}
func arrayUnzstd([]byte,int64)([]byte,error){panic("Zstd excluded")}
STUB
cp studies/4675/regression_test.go "$w/"
set +e
(cd "$w";go test -v send.go regression_test.go)>studies/4675/out/preflight.txt 2>studies/4675/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4675/out/preflight.exit;exit "$x"
