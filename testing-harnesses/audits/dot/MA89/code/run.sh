#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?repository clone with DF40}" && pwd)
ma88=$(cd ../MA88 && pwd)
lr52=$(cd ../LR52 && pwd)
if [ ! -r "$ma88/tmp/qualified/zeros3.go" ];then "$ma88/code/run.sh" "$repo";fi
mkdir -p tmp/{control,qualified,lz4} raw/repro
cp "$ma88/tmp/qualified/zeros3.go" tmp/control/
echo '9c0ae60d41f4d5541589ce2ac4627208c8c4a0c7a148aa7105b03438b19b5f2a  tmp/control/zeros3.go'|sha256sum -c -
cp tmp/control/zeros3.go tmp/qualified/
(cd tmp/qualified;patch -p1 --batch --fuzz=0 <../../patches/qualified-after-ma88.patch)
export MA88_ASSETS="$lr52/tmp/assets" MA88_NYC="$ma88/tmp/nyc" MA89_LZ4="$PWD/tmp/lz4" GOMAXPROCS="${GOMAXPROCS:-2}"
export PYTHONPATH="${ARROW_ENV:-"$lr52/tmp/arrow"}"
OPENBLAS_NUM_THREADS=1 python3 code/make_lz4.py "$MA88_ASSETS/nyc-yellow-2024-02.parquet" "$MA89_LZ4" >raw/repro/lz4.tsv
diff -u raw/{lz4.tsv,repro/lz4.tsv}
for v in control qualified;do
 cp "$ma88/code/parquet_test.go" code/{range_test.go,wide_test.go,concurrency_test.go,signed_test.go} "tmp/$v/"
 if [ "$v" = qualified ];then cp code/local_test.go "tmp/$v/";export MA89_STRICT=yes;else export MA89_STRICT=no;fi
 (cd "tmp/$v";go test -race -c -o audit.test zeros3.go *_test.go; ./audit.test -test.v -test.run='^TestMA89') >"raw/repro/$v.txt"
 sed -n 's/^.*\(exact .*\)/\1/p;s/^.*\(multi .*\)/\1/p;s/^.*\(wide .*\)/\1/p;s/^.*\(root .*recipe=.*\)/\1/p;s/^.*\(signed .*hash=.*\)/\1/p' "raw/repro/$v.txt"|LC_ALL=C sort >"raw/repro/$v.receipt"
done
diff -u raw/repro/{control,qualified}.receipt
(cd tmp/qualified; go build -trimpath -o standalone zeros3.go;go vet zeros3.go)
if [ "${MA89_BENCH:-0}" = 1 ];then
 for v in control qualified;do (cd "tmp/$v";go test -c -o bench.test zeros3.go *_test.go);done
 export GOGC=100 ZEROS3_PQ_WORKERS=4
 for r in 1 2 3 4 5;do
  if ((r%2));then order='control qualified';else order='qualified control';fi
  for v in $order;do
   "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkMA89$' -test.benchmem -test.benchtime=65ms >"raw/repro/bench-$r-$v.txt"
   "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkMA89Wide$' -test.benchmem -test.benchtime=70ms >"raw/repro/wide-$r-$v.txt"
  done
 done
fi
