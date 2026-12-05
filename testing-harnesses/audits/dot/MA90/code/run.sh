#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?ZeroS3 clone with DF40}" && pwd)
archive=$(cd "${2:?public source tarballs populated by LR50}" && pwd)
lr53=$(cd ../LR53 && pwd)
lr52=$(cd ../LR52 && pwd)
if [ ! -r "$lr53/tmp/qualified/zeros3.go" ];then "$lr53/code/run.sh" "$repo" "$archive";fi
mkdir -p tmp/{control,qualified,snapshot} raw/repro
cp "$lr53/tmp/qualified/zeros3.go" tmp/control/
for v in qualified snapshot;do cp tmp/control/zeros3.go "tmp/$v/";done
(cd tmp/qualified;patch -p1 --batch --fuzz=0 <../../patches/qualified-after-lr53.patch)
(cd tmp/snapshot;patch -p1 --batch --fuzz=0 <../../patches/selected-footer-after-lr53.patch)
export MA90_ASSETS="$lr52/tmp/assets" MA90_DELTA="$lr53/tmp/assets" GOMAXPROCS="${GOMAXPROCS:-2}"
for v in control qualified snapshot;do
 cp code/{encode_test.go,signed_test.go} "tmp/$v/"
 [ "$v" != qualified ] || cp code/reciprocal_test.go "tmp/$v/"
 if [ "$v" = snapshot ];then export MA90_SNAPSHOT=yes;else export MA90_SNAPSHOT=no;fi
 (cd "tmp/$v";go test -race -c -o audit.test zeros3.go *_test.go; ./audit.test -test.v -test.run='^TestMA90') >"raw/repro/$v.txt"
 sed -n 's/^.*\(native .*wire=.*\) calls=.*/\1/p;s/^.*\(sink .*trace=.*\)/\1/p;s/^.*\(root .*recipe=.*\)/\1/p;s/^.*\(signed .*hash=.*\)/\1/p' "raw/repro/$v.txt"|LC_ALL=C sort >"raw/repro/$v.receipt"
done
diff -u raw/repro/{control,qualified}.receipt
diff -u raw/repro/{control,snapshot}.receipt
(cd tmp/qualified;go build -trimpath -o standalone zeros3.go;go vet zeros3.go)
if [ "${MA90_BENCH:-0}" = 1 ];then
 for v in control qualified;do (cd "tmp/$v";go test -c -o bench.test zeros3.go *_test.go);done
 export GOMAXPROCS=1 GOGC=100
 for r in 1 2 3 4 5;do
  if ((r%2));then order='control qualified';else order='qualified control';fi
  for v in $order;do "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkMA90$' -test.benchmem -test.benchtime=85ms >"raw/repro/bench-$r-$v.txt";done
 done
fi
