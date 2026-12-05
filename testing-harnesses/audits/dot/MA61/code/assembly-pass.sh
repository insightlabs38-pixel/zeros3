#!/usr/bin/env bash
set -euo pipefail
d=$1;cd "$d/ma61"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$d/ma61/tmp"
for m in astock asm parallel;do
 mkdir -p "$m";cp stock/go.mod "$m"/;for z in stock/zeros3*_test.go;do [ -e "$m/$(basename "$z")" ] || ln "$z" "$m/";done
 case "$m" in astock)cp base/zeros3.go "$m"/;;asm)cp tmp/assemble.go "$m/zeros3.go";;parallel)cp tmp/parallel-edges.go "$m/zeros3.go";;esac
 for x in assembly oracle native cycles_hooks edge_tie scattered;do cp "code/$x"_test.go "$m/ma61_$x"_test.go;done
 (cd "$m";go test -c -o "../tmp/$m.test") >"raw/assembly-build-$m.txt" 2>&1
 GOMAXPROCS=3 tmp/"$m".test -test.v -test.timeout 5m -test.run '^TestMA61(AssemblyExact|NativeSelection|RoundedParallelTie|ScatteredOracleReceipts)$' >"raw/assembly-$m.txt"
 grep -oE 'MA61(ASSEMBLE|NATIVE|TIE) .*' "raw/assembly-$m.txt" >"raw/assembly-$m.receipt"
 cmp raw/assembly-astock.receipt "raw/assembly-$m.receipt"
done
for i in {1..3};do
 if ((i%2)); then modes='astock asm parallel';c=2;else modes='parallel asm astock';c=5;fi
 for m in $modes;do
  GOMAXPROCS=1 taskset -c "$c" tmp/"$m".test -test.run '^$' -test.bench '^BenchmarkMA61Assembly$' -test.benchmem -test.benchtime=150ms >"raw/abench-$m-$i.txt"
 done
done
