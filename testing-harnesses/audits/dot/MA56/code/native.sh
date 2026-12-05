#!/bin/bash
set -euo pipefail
repo=${1:?repo};shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw tmp patches
if [ ! -f full/zeros3_test.go ];then
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
fi
cp code/native_test.go full/ma56_native_test.go
for m in "$@";do
 cp code/stock.txt full/ma56_adapter_test.go
 case "$m" in stock) choices=();;all) choices=(scratch seen value split presize);;prefix) choices=(split prefix);;splitreserve) choices=(split reserve);;packed) choices=(keybuf split prefix presize);;stackval) choices=(stack value);;stackseen) choices=(stack seen value);;selected) read -ra choices <raw/selected.txt;;*) choices=("$m");;esac
 for x in "${choices[@]}";do if [ "$x" = value ];then cp code/value.txt full/ma56_adapter_test.go;fi;done
 python3 code/variants.py base/zeros3.go full/zeros3.go "${choices[@]}"
 gofmt -w full/zeros3.go
 if [ "$m" != stock ];then
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 fi
 (cd full;go test -c -o "../tmp/$m.test")
 if [ "$m" = stock ] && [ ! -s tmp/fixtures-ready ];then
  mkdir -p tmp/fixtures
  MA56_SAVE="$PWD/tmp/fixtures" tmp/stock.test -test.v -test.run '^TestMA56Prepare$' >raw/prepare.txt
  echo ready >tmp/fixtures-ready
 fi
 "tmp/$m.test" -test.v -test.count=1 -test.timeout 8m -test.run '^TestMA56(KeyAndCost|SaveExact|AuthorityPlanAndReuse|MemoryFloor)$' >"raw/native-$m.txt" 2>&1
 grep -oE 'MA56(KEY|SAVE|PLAN|FLOOR) .*' "raw/native-$m.txt" >"raw/native-$m.receipt"
 if [ "$m" != stock ];then cmp raw/native-stock.receipt "raw/native-$m.receipt";fi
done
