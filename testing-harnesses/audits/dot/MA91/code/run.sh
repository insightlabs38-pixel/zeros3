#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?ZeroS3 clone with DF40}" && pwd)
archive=$(cd "${2:?LR50 public source tarballs}" && pwd)
ma90=$(cd ../MA90 && pwd)
lr53=$(cd ../LR53 && pwd)
lr52=$(cd ../LR52 && pwd)
if [ ! -r "$ma90/tmp/qualified/zeros3.go" ];then "$ma90/code/run.sh" "$repo" "$archive";fi
mkdir -p tmp/{control,qualified,lookahead,long} raw/repro
cp "$ma90/tmp/qualified/zeros3.go" tmp/control/
for v in qualified lookahead;do cp tmp/control/zeros3.go "tmp/$v/";done
(cd tmp/qualified;patch -p1 --batch --fuzz=0 <../../patches/qualified-after-ma90.patch)
(cd tmp/lookahead;patch -p1 --batch --fuzz=0 <../../patches/lookahead-after-ma90.patch)
export MA91_ASSETS="$lr52/tmp/assets" MA91_LONG="$PWD/tmp/long" MA90_ASSETS="$lr52/tmp/assets" MA90_DELTA="$lr53/tmp/assets"
export GOMAXPROCS="${GOMAXPROCS:-2}" PYTHONPATH="${ARROW_ENV:-"$lr52/tmp/arrow"}"
OPENBLAS_NUM_THREADS=1 python3 code/make_headers.py "$archive/go1.25.0.tar.gz" "$MA91_LONG" >raw/repro/long.tsv
diff -u raw/{long.tsv,repro/long.tsv}
for v in control qualified lookahead;do
 cp code/{physical_test.go,native_test.go,late_test.go,signed_test.go} "tmp/$v/"
 export MA91_STRICT=no MA91_LOOKAHEAD=no MA91_ADAPT_CANDIDATE=no
 if [ "$v" = lookahead ];then export MA91_LOOKAHEAD=yes MA91_STRICT=yes;fi
 if [ "$v" = qualified ];then export MA91_STRICT=yes MA91_ADAPT_CANDIDATE=yes;fi
 (cd "tmp/$v";go test -race -c -o audit.test zeros3.go *_test.go; ./audit.test -test.v -test.run '^TestMA91') >"raw/repro/$v.txt"
 sed -n 's/^.*\(physical .*headers=.*\) calls=.*/\1/p;s/^.*\(native .*wire=.*\) calls=.*/\1/p;s/^.*\(sink .*trace=.*\)/\1/p;s/^.*\(root .*recipe=.*\)/\1/p;s/^.*\(signed .*hash=.*\)/\1/p' "raw/repro/$v.txt"|LC_ALL=C sort >"raw/repro/$v.receipt"
done
diff -u raw/repro/{control,qualified}.receipt
diff -u raw/repro/{control,lookahead}.receipt
(cd tmp/qualified;go build -trimpath -o standalone zeros3.go;go vet zeros3.go)
if [ "${MA91_BENCH:-0}" = 1 ];then
 for v in control qualified;do (cd "tmp/$v";go test -c -o bench.test zeros3.go *_test.go);done
 export GOMAXPROCS=1 GOGC=100
 for r in 1 2 3 4 5;do
  if ((r%2));then order='control qualified';else order='qualified control';fi
  for v in $order;do
   "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkMA91$' -test.benchmem -test.benchtime=80ms >"raw/repro/pages-$r-$v.txt"
   "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkMA91Native$' -test.benchmem -test.benchtime=80ms >"raw/repro/native-$r-$v.txt"
  done
 done
fi
