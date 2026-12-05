#!/bin/bash
set -euo pipefail
repo=${1:?local repository}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p variants tmp raw full
for m in stock typed record import combined;do
 mkdir -p "variants/$m"
 case "$m" in stock)a=();;combined)a=(typed record import);;*)a=("$m");;esac
 cp base/go.mod code/wire_test.go "variants/$m/"
 python3 code/variants.py base/zeros3.go "variants/$m/zeros3.go" "${a[@]}"
 q=stock;case "$m" in typed|combined)q=typed;;esac
 cp "code/$q.txt" "variants/$m/adapter_test.go"
 (cd "variants/$m";gofmt -w zeros3.go adapter_test.go;go test -c -o "../../tmp/$m.test")
 "tmp/$m.test" -test.v -test.run '^TestMA51ExactPlan$' >"raw/exact-$m.txt"
done
git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
cp code/native_test.go full/ma51_native_test.go
for m in stock combined;do
 cp "variants/$m/zeros3.go" full/
 (cd full;go test -c -o "../tmp/native-$m.test")
 ZEROS3_CAS_BATCH_MIB=1 "tmp/native-$m.test" -test.v -test.timeout 6m -test.run '^TestMA51NativeFrames$|^TestAuthorityClosureNegotiatesVersionFeaturesAndDepth$|^TestAuthorityThinClosureUsesDestinationBasesAndFallsBack$' >"raw/native-$m.txt" 2>&1
 grep -o 'MA51NATIVE .*' "raw/native-$m.txt" >"raw/native-$m.receipt"
done
cmp raw/native-stock.receipt raw/native-combined.receipt
