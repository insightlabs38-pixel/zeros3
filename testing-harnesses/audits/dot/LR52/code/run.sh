#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?repository clone with DF40}" && pwd)
p=71441eebdf2d614abc7c912fd19a150460d65c1b
mkdir -p tmp/{control,selected,tail,assets} raw/repro
git -C "$repo" show "$p:zeros3.go" >tmp/control/zeros3.go
echo 'c33bf091e34ad50b64a982f9f0783415efa5b0ba2ca9945a6c3122077cda5432  tmp/control/zeros3.go' | sha256sum -c -
(cd tmp/control
 for f in LR50/patches/capped.patch MA84/patches/selected-after-lr50.patch MA85/patches/selected-after-ma84.patch LR51/patches/selected-after-ma85.patch MA86/patches/qualified-after-lr51.patch MA87/patches/qualified-after-ma86.patch; do
  patch -p1 --batch --fuzz=0 <"../../../$f"
 done)
for v in selected tail; do
 cp tmp/control/zeros3.go "tmp/$v/"
 (cd "tmp/$v"; patch -p1 --batch --fuzz=0 <"../../patches/$v-after-ma87.patch")
done
git -C "$repo" ls-tree -r --name-only "$p" -- testing-harnesses/z3/parquetz3/testdata |
 grep -E '\.parquet$'|while read -r f;do git -C "$repo" show "$p:$f" >"tmp/assets/$(basename "$f")";done
for spec in 'yellow 2024-02' 'green 2025-01'; do
 read -r color date <<<"$spec"
 curl --fail -LsS --max-time 90 --max-filesize 55000000 "https://d37ci6vzurychx.cloudfront.net/trip-data/${color}_tripdata_${date}.parquet" -o "tmp/assets/nyc-$color-$date.parquet"
done
if [ -z "${ARROW_ENV:-}" ];then
 python3 -m pip --disable-pip-version-check install --no-cache-dir --target "$PWD/tmp/arrow" 'pyarrow==21.0.0' 'numpy==2.3.5'
 export PYTHONPATH="$PWD/tmp/arrow"
else export PYTHONPATH="$ARROW_ENV";fi
OPENBLAS_NUM_THREADS=1 python3 code/make_wide.py tmp/assets >raw/repro/wide.tsv
sha256sum -c raw/all-assets.sha256
export LR52_ASSETS="$PWD/tmp/assets" GOMAXPROCS="${GOMAXPROCS:-2}"
for v in control selected tail;do
 cp code/{meta_test.go,directory_test.go,signed_test.go} "tmp/$v/"
 if [ "$v" = tail ];then cp code/tail_test.go "tmp/$v/";fi
 (cd "tmp/$v"; go test -race -c -o audit.test zeros3.go *_test.go; ./audit.test -test.v -test.run '^TestLR52') >"raw/repro/$v.txt"
 sed -n 's/^.*\(native .*meta=.*\)/\1/p;s/^.*\(root .*recipe=.*\)/\1/p;s/^.*\(signed .*hash=.*\)/\1/p' "raw/repro/$v.txt"|LC_ALL=C sort >"raw/repro/$v.receipt"
done
diff -u raw/repro/{control,selected}.receipt
diff -u raw/repro/{control,tail}.receipt
(cd tmp/selected; go build -trimpath -o standalone zeros3.go; go vet zeros3.go)
if [ "${LR52_BENCH:-0}" = 1 ];then
 for v in control selected tail;do (cd "tmp/$v"; go test -c -o bench.test zeros3.go *_test.go); done
 export GOMAXPROCS=1 GOGC=100
 for r in 1 2 3 4 5;do
  if ((r%2));then order='control selected';else order='selected control';fi
  for v in $order;do "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkLR52$' -test.benchmem -test.benchtime=100ms >"raw/repro/bench-$r-$v.txt";done
  tmp/tail/bench.test -test.run='^$' -test.bench='^BenchmarkLR52Tail$' -test.benchmem -test.benchtime=65ms >"raw/repro/tailbench-$r.txt"
  tmp/selected/bench.test -test.run='^$' -test.bench='^BenchmarkLR52Directory$' -test.benchmem -test.benchtime=80ms >"raw/repro/dirbench-$r.txt"
 done
fi
