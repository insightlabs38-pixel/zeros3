#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4942_ROOT="$base/zs-mm4942" ZS4943_EXPORT="$base/zs-mm4943-exports" ZS4939_ROOT="$base/zs-mm4939" ZS4940_EXPORT="$base/zs-mm4940-exports" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/mm4943.XXXXXX");trap 'rm -rf "$w"' EXIT
cat > "$w/stub.go" <<'GO'
package main
func arrayZstd(p []byte,_ bool)[]byte{return append([]byte(nil),p...)}
func arrayUnzstd(p []byte,_ int64)([]byte,error){return append([]byte(nil),p...),nil}
GO
cp studies/4943/regression_test.go studies/4943/large_holdout_test.go "$w/"
{ echo package main;echo 'import("bufio";"container/heap";"os";"bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"io";"math";"sort";"strconv";"strings")';cat studies/4933/implementation.go.txt studies/4937/implementation.go.txt studies/4943/implementation.go.txt; } >"$w/archive.go"
set +e
(cd "$w";go test -v -run '^TestSparseFloatMatrixMarket(Symmetry4943|SymmetryLimits4943|4940|Limits4940)$' stub.go archive.go regression_test.go large_holdout_test.go)>studies/4943/out/preflight.txt 2>studies/4943/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4943/out/preflight.exit;exit "$x"
