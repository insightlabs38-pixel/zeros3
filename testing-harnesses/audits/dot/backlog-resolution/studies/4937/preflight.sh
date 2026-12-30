#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS3358_ROOT="$base/zs-tfidf3358" ZS4926_ROOT="$base/zs-pg4926" ZS4919_ROOT="$base/zs-pg4919" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/sparse4932.XXXXXX");trap 'rm -rf "$w"' EXIT
# Only Go coordinate/bit-lane semantics in extracted preflight. Identity codec
# is deliberately NOT native compression; full native reference uses owner.
cat > "$w/stub.go" <<'GO'
package main
func arrayZstd(p []byte,_ bool)[]byte{return append([]byte(nil),p...)}
func arrayUnzstd(p []byte,_ int64)([]byte,error){return append([]byte(nil),p...),nil}
GO
cp studies/4937/regression_test.go studies/4937/stock_oracle_test.go "$w/"
{ echo package main;echo 'import("bufio";"container/heap";"os";"bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"io";"math";"sort")';cat studies/4933/implementation.go.txt studies/4937/implementation.go.txt; } >"$w/archive.go"
set +e
(cd "$w";go test -v -run '^TestSparseFloatArchiveExternalTranspose(4937|Limits4937)$' stub.go archive.go regression_test.go stock_oracle_test.go)>studies/4937/out/preflight.txt 2>studies/4937/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4937/out/preflight.exit;exit "$x"
