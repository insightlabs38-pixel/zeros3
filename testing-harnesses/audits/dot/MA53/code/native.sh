#!/bin/bash
set -euo pipefail
repo=${1:?repository};shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw tmp patches
if [ ! -f full/zeros3_test.go ];then
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
fi
cp code/native_test.go full/ma53_native_test.go
cp code/virtual_test.go full/ma53_virtual_test.go
for m in "$@";do
 case "$m" in
  stock) opts=() ;;
  all) opts=(scope sorted ordinal cost write);;
  *) opts=("$m");;
 esac
 cp code/stock.txt full/ma53_adapter_test.go
 if [ "$m" = ordinal ] || [ "$m" = all ];then cp code/ordinal.txt full/ma53_adapter_test.go;fi
 python3 code/variants.py base/zeros3.go full/zeros3.go "${opts[@]}"
 gofmt -w full/zeros3.go
 if [ "$m" != stock ];then
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 fi
 (cd full;go test -c -o "../tmp/$m.test")
 "tmp/$m.test" -test.v -test.count=1 -test.timeout 7m -test.run '^TestMA53' >"raw/native-$m.txt" 2>&1
 grep -oE 'MA53(COST|POST|NATIVE|VIRTUAL) .*' "raw/native-$m.txt" >"raw/native-$m.receipt"
 if [ "$m" != stock ];then cmp raw/native-stock.receipt "raw/native-$m.receipt";fi
done
