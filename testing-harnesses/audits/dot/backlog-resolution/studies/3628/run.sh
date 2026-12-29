#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/lr44-slice.XXXXXX");trap 'rm -rf "$w"' EXIT
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOCACHE=/tmp/zs-resume/cache GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off
cp /tmp/zs-base235/zeros3.go "$w/full.go";test "$(git hash-object "$w/full.go")" = 1baf52aba7b0f17a40d9b176629462465becff13
(cd "$w";patch --fuzz=0 -p1 full.go < /tmp/zs-resume/studies/3628/instrumentation.patch)
"$go" build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/full.go" "$w/slice.go" compileDeflateTranslation,parseDeflateTranslate,l44ObserveTranslation,repDirectMax,repObject,unmarshalRep,repProdLimits,repKindDeflateTranslate >studies/3628/out/extract.txt 2>&1
cp studies/3628/reference_codec.go.txt "$w/codec_test.go";cp studies/3628/regression_test.go "$w/"
(cd "$w";"$go" test -v slice.go codec_test.go regression_test.go) >studies/3628/out/standalone.txt 2>&1
