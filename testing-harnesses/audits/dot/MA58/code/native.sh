#!/bin/bash
set -euo pipefail
repo=${1:?repo};shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full tmp raw patches
if [ ! -f full/zeros3_test.go ];then
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
fi
cp code/native_test.go full/ma58_native_test.go
for m in "$@";do
 case "$m" in
 stock) choices=();;
 all) choices=(history ordinal outside external blob rank top);;
 selected) read -ra choices <raw/selected.txt;;
 *) choices=("$m");;
 esac
 python3 code/variants.py base/zeros3.go full/zeros3.go "${choices[@]}"
 gofmt -w full/zeros3.go
 if [ "$m" != stock ];then
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 fi
 (cd full;go test -c -o "../tmp/$m.test")
 "tmp/$m.test" -test.v -test.count=1 -test.run '^TestMA58(RankExact|BuildExact)$' -test.timeout 8m >"raw/native-$m.txt" 2>&1
 grep -oE 'MA58(RANK|BUILD) .*' "raw/native-$m.txt" >"raw/native-$m.receipt"
 if [ "$m" != stock ];then cmp raw/native-stock.receipt "raw/native-$m.receipt";fi
done
