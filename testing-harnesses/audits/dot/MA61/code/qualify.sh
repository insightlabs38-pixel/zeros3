#!/usr/bin/env bash
set -euo pipefail
d=$1
assembly=$2
cd "$d/ma61"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$d/ma61/tmp"
mkdir -p selected
cp stock/go.mod base/zeros3.go selected/
for z in stock/zeros3*_test.go;do [ -e "selected/$(basename "$z")" ] || ln "$z" selected/;done
(cd selected
 for m in combined oracle-both;do git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";done
 if [ "$assembly" = yes ];then git apply --check ../patches/assemble.patch;git apply ../patches/assemble.patch;fi)
for x in edmonds oracle native cycles_hooks assembly scattered edge_tie;do cp "code/$x"_test.go "selected/ma61_$x"_test.go;done
diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go selected/zeros3.go >patches/selected.patch || test "$?" = 1
sha256sum base/zeros3.go selected/zeros3.go >raw/selected-source.sha256
(cd selected;go test -v -count=1 -timeout 10m -run '^TestMA61|^TestB6(EdmondsBruteForce|OracleGap|ScopedRun|DeterministicPlan)$|^TestDF24PlanCacheExact$') >raw/selected-suite.txt 2>&1
for x in EDMONDS ORACLE NATIVE ASSEMBLE TIE;do grep -o "MA61$x .*" raw/selected-suite.txt >"raw/selected-$x.receipt";done
cmp raw/selected-EDMONDS.receipt raw/edmonds-stock.receipt
for x in ORACLE NATIVE;do grep "^MA61$x " raw/oracle-oracle-stock.receipt >"tmp/native-$x.expected";cmp "tmp/native-$x.expected" "raw/selected-$x.receipt";done
for x in ASSEMBLE TIE;do grep "^MA61$x " raw/assembly-astock.receipt >"tmp/native-$x.expected";cmp "tmp/native-$x.expected" "raw/selected-$x.receipt";done
(cd selected;go test -race -v -count=1 -timeout 8m -run '^TestMA61(EdmondsOracle|NativeSelection|ScatteredOracleReceipts|RoundedParallelTie)$|^TestB6EdmondsBruteForce$') >raw/selected-race.txt 2>&1
(cd selected;go vet && echo PASS) >raw/selected-vet.txt 2>&1
(cd selected;go build -trimpath -o ../tmp/zeros3-ma61 zeros3.go;sha256sum zeros3.go ../tmp/zeros3-ma61)>raw/standalone.sha256
printf 'contract expand oracle-both assembly=%s\n' "$assembly" >raw/selection.txt
