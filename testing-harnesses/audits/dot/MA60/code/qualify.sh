#!/usr/bin/env bash
set -euo pipefail
d=$1;here="$d/ma60"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$here/tmp"
cd "$here"
test -s raw/native-stock.receipt
test -s raw/native-patch.receipt
cmp raw/native-stock.receipt raw/native-patch.receipt
grep -q '^PASS$' raw/strict-quality.txt
mkdir -p selected
cp base/zeros3.go stock/go.mod selected/
find stock -maxdepth 1 -name 'zeros3*_test.go' -print0 | xargs -0 -r -I{} ln {} selected/
(cd selected
 for m in flat prefix holder;do git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";done)
for x in partition survivor holder budget budget_quality native;do cp "code/$x"_test.go "selected/ma60_$x"_test.go;done
diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go selected/zeros3.go >patches/selected.patch || test "$?" = 1
sha256sum base/zeros3.go selected/zeros3.go >raw/composed.sha256
(cd selected;go test -v -count=1 -timeout 10m -run '^TestMA60|^TestB6(DeterministicPlan|JointMoveOnly|ClosureIncremental|ScopedRun|HistoryApplyConverges)$|^TestDF(24PlanCacheExact|28PlanCacheScopedKeeps|3CompiledOptimizer)$') >raw/selected-suite.txt 2>&1
grep -oE 'MA60(NATIVE|QUALITY) .*' raw/selected-suite.txt | LC_ALL=C sort >raw/selected.receipt
LC_ALL=C sort raw/native-stock.receipt >tmp/native-stock.receipt.sorted
cmp tmp/native-stock.receipt.sorted raw/selected.receipt
(cd selected;go test -race -v -count=1 -timeout 10m -run '^TestMA60(NativePartitionSurvival|PartitionExact|HolderKeyExact)$|^TestB6(ClosureIncremental|JointMoveOnly)$') >raw/selected-race.txt 2>&1
(cd selected;go vet && echo PASS) >raw/selected-vet.txt 2>&1
(cd selected;go build -trimpath -o ../tmp/zeros3-ma60 zeros3.go;sha256sum zeros3.go ../tmp/zeros3-ma60) >raw/standalone.sha256
