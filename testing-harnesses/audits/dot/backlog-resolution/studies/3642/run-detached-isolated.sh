#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/compact-desc-3642.XXXXXX");trap 'rm -rf "$w"' EXIT
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOCACHE=/tmp/zs-resume/cache GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off
cp "$base/zs-compact-descriptor3642/zeros3.go" "$w/full.go";test "$(git hash-object "$w/full.go")" = 4a44ef26925379e38b4b31c7e6674a826a3b31d2
(cd "$w";patch --fuzz=0 -p1 full.go < /tmp/zs-resume/studies/3642/native.patch)
git hash-object "$w/full.go" >studies/3642/out/candidate-engine.txt
"$go" build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/full.go" "$w/slice.go" prepareDetachedDeflate,prepareCompiledAuthority,compileDeflateTranslation,parseDeflateTranslate,repDirectMax,repObject,manifestV1,chunkRef >studies/3642/out/extract-detached.txt 2>&1
# The source already imports math/rand/v2; the simple AST extractor misses it
# when a package-level name shadows the import in unrelated selected code.
if ! grep -q '"math/rand/v2"' "$w/slice.go";then sed -i '/^import (/a\ "math/rand/v2"' "$w/slice.go";fi
cp studies/3642/{regression,stock_oracle}_test.go "$w/"
(cd "$w";"$go" test -v -run TestBacklogNativeCompiledDetached3642 slice.go regression_test.go stock_oracle_test.go) >studies/3642/out/detached-isolated.txt 2>&1
