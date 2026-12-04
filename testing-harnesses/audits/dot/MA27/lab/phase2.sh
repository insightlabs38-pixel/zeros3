#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1
export GOCACHE="$2" GOMAXPROCS=4
export MA27_FIXTURES="$here/fixtures"
export MA27_DENSE="$here/dense-fixtures"
for a in stock checks emission buffer digest augmented dense; do
  dir="variants/compile-$a";mkdir -p "$dir"
  cp go.mod ma27_test.go ma27_review_test.go "$dir"
  case $a in
    stock) cp zeros3.go "$dir/zeros3.go";;
    checks) flags=parse;;
    emission) flags=proofwrite,headers;;
    buffer) flags=buf;;
    digest) flags=sha;;
    augmented) flags=parse,proofwrite,headers,buf,sha;;
    dense) cp variants/dense.go "$dir/zeros3.go";;
  esac
  if [[ $a != stock && $a != dense ]]; then
    python3 variants.py zeros3.go "$dir/zeros3.go" "$flags"
    "${go}fmt" -w "$dir/zeros3.go"
    diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$dir/zeros3.go" >"patches/$a.patch" || test "$?" = 1
  fi
  (cd "$dir"; "$go" test -c -o "$here/$a.phase2" .) >"raw/$a.phase2-build.log" 2>&1
  echo "built $a"
  if [[ $a = stock ]]; then
    MA27_DENSE_GENERATE="$MA27_DENSE" ./stock.phase2 -test.run='^TestMA27MakeDense$' -test.v >raw/denseseed.log 2>&1
    ./stock.phase2 -test.run='^TestMA27(Cursor|LegacyCopy|DenseWire)$' -test.v >raw/stock.review.log 2>&1
  fi
done
for a in stock checks emission buffer digest augmented; do
 "./$a.phase2" -test.run='^TestMA27Wire$' -test.v >"raw/$a.phase2-wire.log"
 cmp <(grep '^WIRE ' raw/stock.phase2-wire.log) <(grep '^WIRE ' "raw/$a.phase2-wire.log")
done
./dense.phase2 -test.run='^TestMA27DenseWire$' -test.v >raw/dense.review.log 2>&1
cmp <(grep '^DENSE ' raw/stock.review.log) <(grep '^DENSE ' raw/dense.review.log)
./stock.phase2 -test.run='^$' -test.bench='BenchmarkMA27Cursor' -test.benchtime=8x -test.count=3 >raw/cursor.log 2>&1
for n in 1 2 3 4 5; do
 if ((n%2)); then order='stock buffer'; else order='buffer stock'; fi
 for a in $order; do
  "./$a.phase2" -test.run='^$' -test.bench='BenchmarkMA27Atomic' -test.benchtime=8x -test.count=1 >"raw/atomic-$n-$a.log" 2>&1
 done
 if ((n%2)); then order='stock dense'; else order='dense stock'; fi
 for a in $order; do
  "./$a.phase2" -test.run='^$' -test.bench='BenchmarkMA27Dense' -test.benchtime=5x -test.count=1 >"raw/deep-$n-$a.log" 2>&1
 done
 if ((n%2)); then order='stock checks emission digest augmented'; else order='augmented digest emission checks stock'; fi
 for a in $order; do
  "./$a.phase2" -test.run='^$' -test.bench='BenchmarkMA27Native/(catalog|shared|large)/(plan|full|changes)$' -test.benchtime=8x -test.count=1 >"raw/variants-$n-$a.log" 2>&1
 done
done
