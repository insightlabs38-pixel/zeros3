#!/usr/bin/env bash
set -euo pipefail
d=$1
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$d/ma60/tmp"
for m in native-stock native-patch strict;do
  mkdir -p "$m"
  cp stock/go.mod "$m"/
  find stock -maxdepth 1 -name 'zeros3*_test.go' -print0 | xargs -0 -r -I{} ln {} "$m"/
  case "$m" in
    native-stock)cp base/zeros3.go "$m/";;
    native-patch)
        python3 code/partition.py base/zeros3.go tmp/with-partition.go flat
        python3 code/survivor.py tmp/with-partition.go "$m/zeros3.go" prefix cut holder;;
    strict)python3 code/budget.py base/zeros3.go "$m/zeros3.go";;
  esac
  gofmt -w "$m/zeros3.go"
  cp code/partition_test.go "$m/ma60_partition_test.go"
  cp code/survivor_test.go "$m/ma60_survivor_test.go"
  cp code/budget_test.go "$m/ma60_budget_test.go"
  cp code/budget_quality_test.go "$m/ma60_budget_quality_test.go"
  cp code/native_test.go "$m/ma60_native_test.go"
  if [ "$m" = native-patch ];then
    cp code/holder_test.go "$m/ma60_holder_test.go"
    diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "$m/zeros3.go" >patches/native-composition.patch || test "$?" = 1
  fi
  (cd "$m";go test -c -o "../tmp/$m.test") >"raw/native-build-$m.txt" 2>&1
  if [ "$m" = strict ];then
    MA60_REQUIRE_STRICT=1 "tmp/$m.test" -test.v -test.timeout 5m -test.run '^TestMA60(BudgetQuality|SearchBudgetProbe|NativeSingleBudgetProbe)$' >raw/strict-quality.txt
  else
    "tmp/$m.test" -test.v -test.timeout 5m -test.run '^TestMA60(NativePartitionSurvival|HolderKeyExact|BudgetQuality)$|^TestB6(DeterministicPlan|JointMoveOnly)$' >"raw/qual-$m.txt"
  fi
done
for m in native-stock native-patch;do grep -oE 'MA60(NATIVE|QUALITY) .*' "raw/qual-$m.txt" >"raw/$m.receipt";done
cmp raw/native-stock.receipt raw/native-patch.receipt
MA60_NATIVE_SMALL="$d/ma60/tmp/small-fixtures" tmp/native-stock.test -test.v -test.timeout 5m -test.run '^TestMA60PrepareSmallNative$' >raw/native-prepare.txt
actual=$(find "$d/lr34/tmp" -maxdepth 1 -type d -name 'wide.*' -print -quit)
bash code/native-timing.sh "$d/lr37/tmp/native-fixtures" "$d/ma60/tmp/small-fixtures" "$actual"
