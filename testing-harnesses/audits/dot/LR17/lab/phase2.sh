#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1
export GOCACHE="$2" GOMAXPROCS=4
export LR17_NATIVE="$here/native-fixtures"
for arm in stock guard;do
 dir="native-$arm"
 mkdir -p "$dir"
 cp go.mod lr17*.go ma27_fixture_test.go "$dir/"
 cp zeros3.go "$dir/zeros3.go"
 if [[ $arm = guard ]];then(cd "$dir";git apply --check ../patches/guarded-export.patch;git apply ../patches/guarded-export.patch);fi
 (cd "$dir"; "$go" test -c -o "$here/$arm.phase2" . >"../raw/$arm.build-phase2.log" 2>&1)
 if [[ $arm = stock ]];then
  LR17_NATIVE_GENERATE="$LR17_NATIVE" ./stock.phase2 -test.run='^TestLR17MakeNative$' -test.v >raw/seed.log 2>&1
 fi
 "./$arm.phase2" -test.run='^TestLR17Native$' -test.v >"raw/$arm.native-exact.log" 2>&1
done
cmp <(grep '^LR17N ' raw/stock.native-exact.log) <(grep '^LR17N ' raw/guard.native-exact.log)
./stock.phase2 -test.run='^TestLR17(Guard|SpillExact|AllEqual)$' -test.v >raw/phase2-exact.log
./stock.phase2 -test.run='^$' -test.bench='BenchmarkLR17Guard' -test.benchtime=2x -test.count=3 >raw/guard.log
./stock.phase2 -test.run='^$' -test.bench='BenchmarkLR17Spill' -test.benchtime=2x -test.count=3 >raw/spill.log
for n in 1 2 3 4 5;do
 if ((n%2));then order='stock guard';else order='guard stock';fi
 for arm in $order;do
  "./$arm.phase2" -test.run='^$' -test.bench='BenchmarkLR17Native' -test.benchtime=4x -test.count=1 >"raw/native-$n-$arm.log"
 done
done
