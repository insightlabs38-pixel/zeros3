#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2
export GOCACHE="$cache" GOMAXPROCS=4 LR17_NATIVE="$here/wide-fixtures"
for a in stock guard;do
 cp wide_native_test.go "native-$a/"
 (cd "native-$a"; "$go" test -c -o "$here/$a.wide" .)
 if [[ $a = stock ]];then
  LR17_WIDE_GENERATE="$LR17_NATIVE" ./stock.wide -test.run='^TestLR17MakeWide$' -test.v >raw/seed-wide.log
 fi
 "./$a.wide" -test.run='^TestLR17WideNative$' -test.v >"raw/$a.wide-exact.log"
done
cmp <(grep '^LR17W ' raw/stock.wide-exact.log) <(grep '^LR17W ' raw/guard.wide-exact.log)
for n in 1 2 3 4 5;do
 if ((n%2));then order='stock guard';else order='guard stock';fi
 for a in $order;do
  "./$a.wide" -test.run='^$' -test.bench='^BenchmarkLR17Wide$' -test.benchtime=3x -test.count=1 >"raw/native-wide$n-$a.log"
 done
done
