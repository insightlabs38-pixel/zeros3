#!/bin/bash
set -euo pipefail
repo=${1:?repo}; shift
prev=9b143b3f17a4e2547fee4d7804a945729952ce84:testing-harnesses/audits/dot/MA56/patches/selected.patch
git -C "$repo" show "$prev" >tmp/ma56.patch
mkdir -p tmp/ma56 tmp/native-fixtures
cp base/zeros3.go tmp/ma56/zeros3.go
(cd tmp/ma56;git apply --check ../ma56.patch;git apply ../ma56.patch)
for f in native capture experiment;do cp "code/${f}_test.go" "full/lr37_${f}_test.go";done
for m in "$@";do
 python3 code/native.py tmp/ma56/zeros3.go full/zeros3.go "$m"
 gofmt -w full/zeros3.go
 if [ "$m" != stock ];then
  diff -u --label a/zeros3.go --label b/zeros3.go tmp/ma56/zeros3.go full/zeros3.go >"patches/ma56-$m.patch" || [ "$?" = 1 ]
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/df39-$m.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/df39-$m.patch";git apply "../patches/df39-$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/native-patch-$m.sha256"
 fi
 if [ "$m" = scale ];then rm -f full/lr37_codec_test.go;else cp code/codec.go full/lr37_codec_test.go;fi
 if [[ ! -x "tmp/native-$m.test" ]] || ! grep -q "^PASS$" "raw/native-$m.txt";then
 (cd full;go test -c -o "../tmp/native-$m.test")
 if [ "$m" = stock ] && [ ! -s tmp/native-fixtures-ready ];then
   LR37_NATIVE_SAVE="$PWD/tmp/native-fixtures" tmp/native-stock.test -test.v -test.count=1 -test.timeout 5m -test.run '^TestLR37NativePrepare$' >raw/native-prepare.txt 2>&1
   echo ready >tmp/native-fixtures-ready
 fi
 LR37_NATIVE_MODE="$m" LR37_NATIVE_FIXTURE="$PWD/tmp/native-fixtures" "tmp/native-$m.test" -test.v -test.count=1 -test.timeout 7m -test.run '^TestLR37(NativeReuse|NativeEnvelope)$' >"raw/native-$m.txt" 2>&1
 fi
 grep -oE 'LR37NATIVE .*' "raw/native-$m.txt" | sed -E 's/codec=[^ ]+ frame=[0-9]+ raw=[0-9]+ old=[a-f0-9]+ //' >"raw/native-$m.receipt"
 test "$(wc -l <"raw/native-$m.receipt")" = 3
 if [ "$m" = scale ];then
  test "$(grep -c 'LR37LEGACY ' raw/native-scale.txt)" = 2
  test "$(grep -c 'LR37ENVELOPE ' raw/native-scale.txt)" = 4
 fi
 cmp raw/native-stock.receipt "raw/native-$m.receipt"
 if [ "$m" != stock ];then
   (cd full;go build -trimpath -o "../tmp/zeros3-lr37-$m" zeros3.go;sha256sum zeros3.go "../tmp/zeros3-lr37-$m") >"raw/native-standalone-$m.txt" 2>&1
 fi
done
