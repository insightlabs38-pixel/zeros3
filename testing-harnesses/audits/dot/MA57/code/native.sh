#!/bin/bash
set -euo pipefail
repo=${1:?repo};shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full tmp raw patches
if [ ! -f full/zeros3_test.go ];then
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
fi
cp code/native_test.go full/ma57_native_test.go
for m in "$@";do
 if [ "$m" = selected ];then cp code/extra_test.go full/ma57_extra_test.go;else rm -f full/ma57_extra_test.go;fi
 case "$m" in
 stock) choices=();;
 edges) choices=(shadow edges);;
 lazy) choices=(lazy stack);;
 reuse) choices=(epoch reuse);;
 all) choices=(dirty shadow edges stack epoch probe whole);;
 selected) read -ra choices <raw/selected.txt;;
 *) choices=("$m");;
 esac
 rm -f full/ma57_epoch_test.go full/ma57_layout_native_test.go
 for option in "${choices[@]}";do if [ "$option" = layout ];then cp code/layout_native_test.go full/ma57_layout_native_test.go;fi;done
 for option in "${choices[@]}";do if [ "$option" = epoch ] || [ "$option" = lazy ];then cp code/epoch_test.go full/ma57_epoch_test.go;fi;done
 python3 code/variants.py base/zeros3.go full/zeros3.go "${choices[@]}"
 gofmt -w full/zeros3.go
 if [ "$m" != stock ];then
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 fi
 (cd full;go test -c -o "../tmp/$m.test")
 "tmp/$m.test" -test.v -test.count=1 -test.run '^TestMA57(InvalidateExact|StateExact|ProbeExact|NativePlan|EpochWrap|NativeLayoutBits|TouchLifetime|NativePlacementOccupancy)$' -test.timeout 9m >"raw/native-$m.txt" 2>&1
 grep -oE 'MA57(INVALID|STATE|PROBE|PLAN) .*' "raw/native-$m.txt" >"raw/native-$m.receipt"
 if [ "$m" != stock ];then cmp raw/native-stock.receipt "raw/native-$m.receipt";fi
done
