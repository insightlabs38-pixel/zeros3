#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2
export GOCACHE="$cache" GOMAXPROCS=4 LR18_NATIVE_WIRES="$here/native-wires"
for arm in baseline candidate;do
 dir="$here/full-$arm";mkdir -p "$dir"
 cp go.mod lr18_full_test.go "$dir/"
 if [[ $arm = baseline ]];then cp ma28-base/zeros3.go "$dir/zeros3.go";else cp variants-ma28 "$dir/zeros3.go";fi
 (cd "$dir"; "$go" test -c -o "$here/$arm.full" . >"../raw/build-$arm.log" 2>&1)
 if [[ $arm = baseline ]];then LR18_GENERATE=yes ./baseline.full -test.run='^TestLR18MakeWires$' -test.v >raw/wire-seed.log;fi
 "./$arm.full" -test.run='^TestLR18FullProof$' -test.v >"raw/wire-$arm.log"
done
cmp <(grep '^LR18WIRE ' raw/wire-baseline.log) <(grep '^LR18WIRE ' raw/wire-candidate.log)
for n in 1 2 3 4 5;do
 if ((n%2));then order='baseline candidate';else order='candidate baseline';fi
 for arm in $order;do
  "./$arm.full" -test.run='^$' -test.bench='^BenchmarkLR18Full$' -test.benchtime=4x -test.count=1 >"raw/full-$n-$arm.log"
 done
done
