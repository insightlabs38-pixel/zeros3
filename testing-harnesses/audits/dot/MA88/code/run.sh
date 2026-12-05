#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?ZeroS3 clone with DF40 commit}" && pwd)
lr52=$(cd ../LR52 && pwd)
# Reuse a verified LR52 inventory and source, or reconstruct them using LR52.
if [ ! -r "$lr52/tmp/selected/zeros3.go" ]; then "$lr52/code/run.sh" "$repo"; fi
(cd "$lr52"; sha256sum -c raw/all-assets.sha256)
mkdir -p tmp/{control,qualified,nyc} raw/repro
cp "$lr52/tmp/selected/zeros3.go" tmp/control/
echo '6d129240c46da9a07083e590650fd6f88acddd137ed8d80fdf22097208029839  tmp/control/zeros3.go' |sha256sum -c -
cp tmp/control/zeros3.go tmp/qualified/
(cd tmp/qualified;patch -p1 --batch --fuzz=0 <../../patches/qualified-after-lr52.patch)
export MA88_ASSETS="$lr52/tmp/assets" MA88_NYC="$PWD/tmp/nyc" GOMAXPROCS="${GOMAXPROCS:-2}"
export PYTHONPATH="${ARROW_ENV:-"$lr52/tmp/arrow"}"
OPENBLAS_NUM_THREADS=1 python3 code/make_nyc.py "$MA88_ASSETS/nyc-yellow-2024-02.parquet" "$MA88_NYC" >raw/repro/nyc.tsv
diff -u raw/{nyc.tsv,repro/nyc.tsv}
for v in control qualified; do
 cp code/{parquet_test.go,nyc_test.go,signed_test.go,multiblock_test.go} "tmp/$v/"
 if [ "$v" = qualified ];then cp code/{match_writer_test.go,ring_test.go} "tmp/$v/";fi
 (cd "tmp/$v";go test -race -c -o audit.test zeros3.go *_test.go; ./audit.test -test.v -test.run='^TestMA88') >"raw/repro/$v.txt"
 sed -n 's/^.*\(native .*\)/\1/p;s/^.*\(nyc .*\)/\1/p;s/^.*\(root .*\)/\1/p;s/^.*\(signed .*\)/\1/p;s/^.*\(multi hint=.*\)/\1/p' "raw/repro/$v.txt"|LC_ALL=C sort >"raw/repro/$v.receipt"
done
diff -u raw/repro/{control,qualified}.receipt
(cd tmp/qualified;go build -trimpath -o standalone zeros3.go;go vet zeros3.go)
if [ "${MA88_BENCH:-0}" = 1 ];then
 for v in control qualified;do (cd "tmp/$v";go test -c -o bench.test zeros3.go *_test.go);done
 export GOMAXPROCS=1 GOGC=100
 for r in 1 2 3 4 5;do
  if ((r%2));then order='control qualified';else order='qualified control';fi
  for v in $order;do
   "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkMA88$' -test.benchmem -test.benchtime=95ms >"raw/repro/bench-$r-$v.txt"
   "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkMA88NYC$' -test.benchmem -test.benchtime=75ms >"raw/repro/nyc-$r-$v.txt"
  done
 done
fi
