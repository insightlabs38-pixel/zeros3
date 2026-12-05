#!/usr/bin/env bash
set -euo pipefail
d=$1; cd "$d/ma61"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$d/ma61/tmp"
for m in oracle-stock oracle-compact oracle-choices oracle-both assembly;do
 mkdir -p "$m"; cp stock/go.mod "$m"/; for z in stock/zeros3*_test.go;do [ -e "$m/$(basename "$z")" ] || ln "$z" "$m/";done
 case "$m" in
  oracle-stock)python3 code/trace_cycles.py base/zeros3.go "$m/zeros3.go";;
  oracle-compact|oracle-choices)python3 code/oracle.py base/zeros3.go "$m/zeros3.go" "$(echo "$m" | cut -d- -f2)";;
  oracle-both)python3 code/oracle.py base/zeros3.go "$m/zeros3.go" compact choices;;
  assembly)python3 code/assemble.py base/zeros3.go "$m/zeros3.go";;
 esac
 gofmt -w "$m/zeros3.go"
 cp code/oracle_test.go "$m/ma61_oracle_test.go"
 cp code/native_test.go "$m/ma61_native_test.go"
 cp code/cycles_hooks_test.go "$m/ma61_cycles_hooks_test.go"
 (cd "$m";go test -c -o "../tmp/$m.test") >"raw/oracle-build-$m.txt" 2>&1
 GOMAXPROCS=3 tmp/"$m".test -test.v -test.timeout 5m -test.run '^TestMA61(OracleFixedChoices|NativeSelection)$' >"raw/oracle-$m.txt"
 grep -oE 'MA61(ORACLE|NATIVE) .*' "raw/oracle-$m.txt" >"raw/oracle-$m.receipt"
 cmp raw/oracle-oracle-stock.receipt "raw/oracle-$m.receipt"
 if [ "$m" != oracle-stock ];then diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "$m/zeros3.go" >"patches/$m.patch" || test "$?" = 1;fi
done
for i in {1..4};do
 if ((i%2));then modes='oracle-stock oracle-compact oracle-choices oracle-both';c=2;else modes='oracle-both oracle-choices oracle-compact oracle-stock';c=5;fi
 for m in $modes;do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA61Oracle$' -test.benchmem -test.benchtime=150ms >"raw/obench-$m-$i.txt"
 done
done
actual=$(find "$d/lr34/tmp" -maxdepth 1 -type d -name 'wide.*' -print -quit)
for f in text-wide ladder-wide group-true;do
 path="$d/lr37/tmp/native-fixtures";if [ "$f" = group-true ];then path=$actual;fi
 GOMAXPROCS=3 MA61_FIXTURES="$path" MA61_FAMILY="$f" "tmp/oracle-stock.test" -test.v -test.run '^TestMA61NativeCycles$' >"raw/cycles-$f.txt"
done
