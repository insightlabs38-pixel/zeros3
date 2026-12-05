#!/bin/bash
set -euo pipefail
repo=${1:?repo};shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw tmp patches
if [ ! -f full/zeros3_test.go ];then
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
fi
cp code/native_test.go full/ma54_native_test.go
for m in "$@";do
 case "$m" in stock) modes=();;all) modes=(roots visit memo bin);;visitstream) modes=(visit stream);;selected) read -ra modes <raw/selected.txt;;*) modes=("$m");;esac
 python3 code/variants.py base/zeros3.go full/zeros3.go "${modes[@]}"
 gofmt -w full/zeros3.go
 if [ "$m" != stock ];then
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 fi
 (cd full;go test -c -o "../tmp/$m.test")
 if [ "$m" = stock ] && [ ! -f tmp/fixtures-ready ];then
  mkdir -p tmp/fixtures
  MA54_SAVE="$PWD/tmp/fixtures" tmp/stock.test -test.v -test.run '^TestMA54Prepare$' >raw/prepare.txt
  printf 'ok\n' >tmp/fixtures-ready
 fi
 if [ "$m" = stock ] && [ ! -d tmp/fixtures/burst ];then
  MA54_SAVE="$PWD/tmp/fixtures" MA54_ONLY=burst tmp/stock.test -test.v -test.run '^TestMA54Prepare$' >>raw/prepare.txt
 fi
 test -s tmp/fixtures-ready
 w=$(mktemp -d "$PWD/tmp/ma54-fixture.XXXXXXXX")
 cp -a tmp/fixtures/. "$w/"
 MA54_STORE="$w" "tmp/$m.test" -test.v -test.count=1 -test.run '^TestMA54(Catalog|Compaction|CompactionDescriptor|JournalSuffix|RootPairs)$' >"raw/native-$m.txt" 2>&1
 rm -rf -- "$w"
 grep -oE 'MA54(CAT|TAIL|JOURNAL|REFUSE|PAIRS) .*' "raw/native-$m.txt" >"raw/native-$m.receipt"
 if [ "$m" != stock ];then cmp raw/native-stock.receipt "raw/native-$m.receipt";fi
done
