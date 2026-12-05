#!/bin/bash
set -euo pipefail
cp code/dir_file_test.go full/ma53_dir_file_test.go
cp code/stock.txt full/ma53_adapter_test.go
cp code/long_test.go full/ma53_long_test.go
# Recompile only the file cohort against an unchanged stock source and the
# two follow-up directory alternatives, leaving the original matrix intact.
for m in stock dir dirread;do
 case "$m" in stock) modes=();;dir) modes=(dir);;dirread) modes=(dir read);;esac
 python3 code/variants.py base/zeros3.go full/zeros3.go "${modes[@]}"
 gofmt -w full/zeros3.go
 if [ "$m" != stock ];then
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 fi
 (cd full;go test -c -o "../tmp/dir-$m.test")
 "tmp/dir-$m.test" -test.v -test.run '^TestMA53(DirFile|Posting|PostingShortSource)$|^TestC15SimilarityRunGeometry$' >"raw/dir-exact-$m.txt"
 grep -oE 'MA53(FILE|POST) .*' "raw/dir-exact-$m.txt" >"raw/dir-$m.receipt"
 if [ "$m" != stock ];then cmp raw/dir-stock.receipt "raw/dir-$m.receipt";fi
done
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=5;ms=(dirread dir stock);else c=2;ms=(stock dir dirread);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/dir-$m.test" -test.run '^$' -test.bench '^BenchmarkMA53OpenPosting(File)?$' -test.benchtime 140ms -test.benchmem >"raw/dirbench-$m-$i.txt"
 done
done
python3 code/summarize.py dirbench >raw/dir-summary.tsv
