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
"$w/extract" "$w/full.go" "$w/slice.go" prepareCompiledAuthority,compileDeflateTranslation,parseDeflateTranslate,repDirectMax,repObject,manifestV1,chunkRef >studies/3642/out/extract.txt 2>&1
cp studies/3642/regression_test.go "$w/"
(cd "$w";"$go" test -v slice.go regression_test.go) >studies/3642/out/standalone.txt 2>&1
