#!/bin/bash
set -euo pipefail
mkdir -p raw tmp
for m in "$@";do
 mkdir -p "variants/$m"
 case "$m" in stock)a=();;combined)a=(skip unroll fast);;*)a=("$m");;esac
 cp base/go.mod code/anchor_test.go "variants/$m/"
 python3 code/variants.py base/zeros3.go "variants/$m/zeros3.go" "${a[@]}"
 (cd "variants/$m";gofmt -w zeros3.go;go test -c -o "../../tmp/$m.test")
 "tmp/$m.test" -test.v -test.run '^TestLR35ExactAnchors$' >"raw/exact-$m.txt" 2>&1
 if [ "$m" != stock ];then diff -u <(grep -o 'LR35ANCHOR .*' raw/exact-stock.txt) <(grep -o 'LR35ANCHOR .*' "raw/exact-$m.txt");fi
done
