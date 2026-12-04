#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2
export GOCACHE="$cache" GOMAXPROCS=4 MA28_WIRES="$here/native-wires"
for a in scratch scratchmax records decoder streamimport;do
 dir="variants/$a";mkdir -p "$dir"
 cp go.mod ma28_test.go ma27_fixture_test.go "$dir/"
 case $a in
  scratch) python3 variants.py zeros3.go "$dir/zeros3.go" reader,caps;;
  scratchmax) python3 variants.py zeros3.go "$dir/zeros3.go" reader,capsmax;;
  records) python3 variants.py zeros3.go "$dir/zeros3.go" records,manifest;;
  decoder) python3 variants.py zeros3.go "$dir/zeros3.go" decoder;;
  streamimport) python3 importstream.py variants/initial.go "$dir/zeros3.go";;
 esac
 "${go}fmt" -w "$dir/zeros3.go"
 diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$dir/zeros3.go" >"patches/$a.patch" || test "$?" = 1
 (cd "$dir"; "$go" test -c -o "$here/$a.test" .) >"raw/build-$a.log" 2>&1
 "./$a.test" -test.run='^TestMA28(ReadExact|ImportExact)$' -test.v >"raw/$a-exact.log"
 cmp <(grep -E '^(READ|IMPORT) ' raw/stock-exact.log) <(grep -E '^(READ|IMPORT) ' "raw/$a-exact.log")
done
for n in 1 2 3 4 5;do
 if ((n%2));then order='stock scratch scratchmax records decoder';else order='decoder records scratchmax scratch stock';fi
 for a in $order;do
  "./$a.test" -test.run='^$' -test.bench='BenchmarkMA28Verify/(empty|tiny|catalog|shared|wide)/(full|changes|same)' -test.benchtime=4x -test.count=1 >"raw/decomposed-$n-$a.log"
 done
 if ((n%2));then order='stock initial streamimport';else order='streamimport initial stock';fi
 for a in $order;do
  "./$a.test" -test.run='^$' -test.bench='BenchmarkMA28Reimport' -test.benchtime=3x -test.count=1 >"raw/reimport-$n-$a.log"
 done
done
