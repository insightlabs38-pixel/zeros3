#!/bin/bash
set -euo pipefail
repo=${1:?repository}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p variants/{df39,df39-combined} raw/direct
git -C "$repo" archive "$pin" -- go.mod zeros3.go | tar -xf - -C variants/df39
python3 code/variants.py variants/df39/zeros3.go combined variants/df39-combined/zeros3.go
gofmt -w variants/df39-combined/zeros3.go
cp variants/df39/go.mod variants/df39-combined/
for v in df39 df39-combined; do
 cp code/{meta_test,geometry_test}.go variants/stock/native_test.go "variants/$v/"
 (cd "variants/$v"; go test -c -o "$v.test")
 for h in '' http-fast http-dense; do
  LR29_HOLDOUT="$h" "variants/$v/$v.test" -test.run '^(TestLR29Native|TestMA41CanonicalWidths)$' -test.v -test.timeout=6m >"raw/direct/$v.${h:-primary}.log" 2>&1
 done
 "$PWD/variants/$v/$v.test" -test.run "^TestMA41RangeGeometry$" -test.v -test.timeout=6m >"raw/direct/$v.geometry.log" 2>&1
done
sha256sum variants/df39*/zeros3.go >raw/direct/source.sha256
