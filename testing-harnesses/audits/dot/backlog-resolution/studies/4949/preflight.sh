#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4942_ROOT="$base/zs-mm4942" ZS4946_ROOT="$base/zs-mm4946" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/tri4949.XXXXXX");trap 'rm -rf "$w"' EXIT
cat > "$w/stub.go" <<'GO'
package main
func arrayZstd(p []byte,_ bool)[]byte{return append([]byte(nil),p...)}
func arrayUnzstd(p []byte,_ int64)([]byte,error){return append([]byte(nil),p...),nil}
GO
cp studies/4949/regression_test.go "$w/"
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"io";"math";"math/bits";"sort")';cat studies/4933/implementation.go.txt studies/4934/implementation.go.txt studies/4949/implementation.go.txt; } >"$w/archive.go"
set +e
(cd "$w";go test -v -run '^TestSparseTriangleTile(Archive4949|Limits4949|VerifiedView4949)$' stub.go archive.go regression_test.go)>studies/4949/out/preflight.txt 2>studies/4949/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4949/out/preflight.exit;exit "$x"
