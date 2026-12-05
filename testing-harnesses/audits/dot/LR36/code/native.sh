#!/bin/bash
set -euo pipefail
repo=${1:?repo};shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
ma54=437b632e0aeeba6894ef8e6f30d4d999dc732826:testing-harnesses/audits/dot/MA54/code
mkdir -p full raw tmp patches
if [ ! -f full/zeros3_test.go ];then
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
 git -C "$repo" show "$ma54/native_test.go" >full/ma54_native_test.go
 git -C "$repo" show "$ma54/gate_test.go" >full/ma54_gate_test.go
fi
cp code/native_test.go full/lr36_native_test.go
if [ -f code/legacy_test.go ];then cp code/legacy_test.go full/lr36_legacy_test.go;fi
for m in "$@";do
 python3 code/variants.py base/composed.go full/zeros3.go "$m"
 gofmt -w full/zeros3.go
 if [ "$m" != stock ];then
  cp code/crc_test.go full/lr36_crc_test.go
  diff -u --label a/zeros3.go --label b/zeros3.go base/composed.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
  cp base/composed.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 else
  rm -f full/lr36_crc_test.go
 fi
 (cd full;go test -c -o "../tmp/$m.test")
 "tmp/$m.test" -test.v -test.count=1 -test.timeout 7m -test.run '^TestLR36|^TestMA54(Compaction|CompactionDescriptor|StreamGateBoundary)$|^TestAuthoritySimilarityCompaction$' >"raw/native-$m.txt" 2>&1
 grep -oE '(LR36(BAND|REFUSE)|MA54(TAIL|REFUSE)) .*' "raw/native-$m.txt" >"raw/native-$m.receipt"
 if [ "$m" != stock ];then cmp raw/native-stock.receipt "raw/native-$m.receipt";fi
done
