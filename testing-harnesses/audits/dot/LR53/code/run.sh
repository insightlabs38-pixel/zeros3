#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?ZeroS3 clone with DF40 commit}" && pwd)
archives=$(cd "${2:?public Go, SQLite and libarchive tarballs from LR50}" && pwd)
ma89=$(cd ../MA89 && pwd)
ma88=$(cd ../MA88 && pwd)
lr52=$(cd ../LR52 && pwd)
if [ ! -r "$ma89/tmp/qualified/zeros3.go" ];then "$ma89/code/run.sh" "$repo";fi
mkdir -p tmp/{control,qualified,assets} raw/repro
cp "$ma89/tmp/qualified/zeros3.go" tmp/control/
cp tmp/control/zeros3.go tmp/qualified/
(cd tmp/qualified;patch -p1 --batch --fuzz=0 <../../patches/qualified-after-ma89.patch)
export LR53_ASSETS="$PWD/tmp/assets" LR53_LEGACY="$lr52/tmp/assets/pa_delta.parquet" GOMAXPROCS="${GOMAXPROCS:-2}"
export PYTHONPATH="${ARROW_ENV:-"$lr52/tmp/arrow"}"
OPENBLAS_NUM_THREADS=1 python3 code/make_delta.py "$LR53_ASSETS" "$archives" >raw/repro/corpus.tsv
diff -u raw/{corpus.tsv,repro/corpus.tsv}
for v in control qualified;do
  cp "$ma88/code/parquet_test.go" code/{coverage_test.go,delta_test.go,reference_test.go,signed_test.go,engine_test.go} "tmp/$v/"
  (cd "tmp/$v";go test -race -c -o audit.test zeros3.go *_test.go; ./audit.test -test.v -test.run='^TestLR53') >"raw/repro/$v.txt"
  sed -n 's/^.*\(native .*\)/\1/p;s/^.*\(width grid .*\)/\1/p;s/^.*\(legacy .*\)/\1/p;s/^.*\(root .*recipe=.*\)/\1/p;s/^.*\(signed .*hash=.*\)/\1/p' "raw/repro/$v.txt"|LC_ALL=C sort >"raw/repro/$v.receipt"
done
diff -u raw/repro/{control,qualified}.receipt
(cd tmp/qualified;go build -trimpath -o standalone zeros3.go;go vet zeros3.go)
if [ "${LR53_FUZZ:-0}" = 1 ];then (cd tmp/qualified;go test zeros3.go *_test.go -run='^$' -fuzz='^FuzzLR53Exact$' -fuzztime=25s -parallel=2);fi
if [ "${LR53_BENCH:-0}" = 1 ];then
  for v in control qualified;do (cd "tmp/$v";go test -c -o bench.test zeros3.go *_test.go);done
  export GOMAXPROCS=1 GOGC=100
  for r in 1 2 3 4 5;do
    if ((r%2));then order='control qualified';else order='qualified control';fi
    for v in $order;do
      "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkLR53Widths$' -test.benchmem -test.benchtime=45ms >"raw/repro/widths-$r-$v.txt"
      "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkLR53Native$' -test.benchmem -test.benchtime=55ms >"raw/repro/native-$r-$v.txt"
      "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkLR53Engine$' -test.benchmem -test.benchtime=65ms >"raw/repro/engine-$r-$v.txt"
    done
  done
fi
