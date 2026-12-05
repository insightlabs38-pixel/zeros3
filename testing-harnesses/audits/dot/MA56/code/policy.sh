#!/bin/bash
set -euo pipefail
repo=${1:?repository}
test -s raw/bench-pairs.tsv
cp code/policy_test.go full/ma56_policy_test.go
cp code/extended_test.go full/ma56_extended_test.go
# Establish that stock fails specifically on positive overflow and the real
# negative GOGC metric, and that the two fixes do not hide each other's failure.
for m in baseline gogc mib;do
 case "$m" in baseline) choices=();;*) choices=("$m");;esac
 cp code/stock.txt full/ma56_adapter_test.go
 python3 code/variants.py base/zeros3.go full/zeros3.go "${choices[@]}"
 gofmt -w full/zeros3.go
 if [ "$m" != baseline ];then
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 fi
 (cd full;go test -c -o "../tmp/$m-policy.test")
 for lane in Runtime CLI;do
  expect=1
  if [[ ( "$m" = gogc && "$lane" = Runtime ) || ( "$m" = mib && "$lane" = CLI ) ]];then expect=0;fi
  set +e
  "tmp/$m-policy.test" -test.v -test.count=1 -test.timeout 35s -test.run "^TestMA56SoftLimit$lane\$" >"raw/policy-$m-$lane.txt" 2>&1
  got=$?
  set -e
  if [ "$got" != "$expect" ];then cat "raw/policy-$m-$lane.txt";exit 2;fi
 done
done
grep -q 'setting=off.*signed=-1.*effective=9223372036854775807' raw/policy-baseline-Runtime.txt
grep -q 'setting=off.*signed=-1.*effective=33554432' raw/policy-gogc-Runtime.txt
grep -q '^--- FAIL: TestMA56SoftLimitCLI' raw/policy-baseline-CLI.txt
grep -q '^--- PASS: TestMA56SoftLimitCLI' raw/policy-mib-CLI.txt
tmp/baseline-policy.test -test.v -test.count=1 -test.timeout 8m -test.run '^TestMA56(ReadTablePriorityCap|ReadKeyRandomized|ReadCacheAfterReopen)$' >raw/extended-baseline.txt 2>&1
grep -oE 'MA56(KEY|SAVE|PLAN) .*' raw/extended-baseline.txt >raw/extended-baseline.receipt
