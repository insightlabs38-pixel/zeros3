#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2
export GOCACHE="$cache" GOMAXPROCS=4 MA28_WIRES="$here/native-wires"
dir=variants/parsed
mkdir -p "$dir"
cp go.mod ma28_test.go ma27_fixture_test.go "$dir/"
cp variants/parsed.go "$dir/zeros3.go"
(cd "$dir"; "$go" test -c -o "$here/parsed.test" . >../../raw/build-parsed.log 2>&1)
./parsed.test -test.run='^TestMA28(ReadExact|ImportExact)$' -test.v >raw/parsed-exact.log
cmp <(grep -E '^(READ|IMPORT) ' raw/stock-exact.log) <(grep -E '^(READ|IMPORT) ' raw/parsed-exact.log)
for n in 1 2 3 4 5;do
 if ((n%2));then order='stock parsed';else order='parsed stock';fi
 for a in $order;do
  "./$a.test" -test.run='^$' -test.bench='BenchmarkMA28Verify/(catalog|shared|wide)/full' -test.benchtime=3x -test.count=1 >"raw/parsed-$n-$a.log"
 done
done
