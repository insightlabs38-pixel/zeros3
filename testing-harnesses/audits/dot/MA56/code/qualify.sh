#!/bin/bash
set -euo pipefail
repo=${1:?repository}
read -ra choices <raw/selected.txt
test -n "${choices[*]}"
old=db6cf4ab91a4c62e2bb5a2051491889e435ad84b:testing-harnesses/audits/dot/MA55/patches/composed.patch
git -C "$repo" show "$old" >tmp/ma55-composed.patch
mkdir -p tmp/ma55
cp base/zeros3.go tmp/ma55/
(cd tmp/ma55; git apply --check ../ma55-composed.patch; git apply ../ma55-composed.patch)
cp code/native_test.go full/ma56_native_test.go
cp code/extended_test.go full/ma56_extended_test.go
cp code/policy_test.go full/ma56_policy_test.go
cp code/prefix_test.go full/ma56_prefix_test.go
cp code/stock.txt full/ma56_adapter_test.go
for x in "${choices[@]}";do if [ "$x" = value ];then cp code/value.txt full/ma56_adapter_test.go;fi;done
affected='^TestMA56(KeyAndCost|SaveExact|AuthorityPlanAndReuse|MemoryFloor|ReadTablePriorityCap|SavePrefixExact|ReadKeyRandomized|ReadCacheAfterReopen|SoftLimitRuntime|SoftLimitCLI)$|^TestDF17(ReadMemoExact|DefaultPlanUnchanged)$|^TestDF32SoftLimitPolicy$|^TestDF24PlanCache(Exact|ApplyEquivalent|Incremental|Restart|Damage|Evict|Params|CannotHideRot)$|^TestDF28PlanCache(Retention|ScopedKeeps|Upgrade|YieldsToPayload)$'
for q in selected composed;do
 origin=base/zeros3.go
 if [ "$q" = composed ];then origin=tmp/ma55/zeros3.go;fi
 python3 code/variants.py "$origin" full/zeros3.go "${choices[@]}"
 gofmt -w full/zeros3.go
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$q.patch" || [ "$?" = 1 ]
 cp base/zeros3.go tmp/zeros3.go
 (cd tmp;git apply --check "../patches/$q.patch";git apply "../patches/$q.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$q.sha256"
 (
  cd full
  go test -v -count=1 -timeout 9m -run "$affected"
  if [ "$q" = composed ];then go test -race -count=1 -timeout 8m -run '^TestMA56(KeyAndCost|SaveExact|AuthorityPlanAndReuse|MemoryFloor|ReadTablePriorityCap|SavePrefixExact|ReadKeyRandomized|ReadCacheAfterReopen|SoftLimitRuntime|SoftLimitCLI)$|^TestDF24PlanCache(Exact|Restart|Damage)$';fi
  go build -trimpath -o "../tmp/zeros3-ma56-$q" zeros3.go
  sha256sum zeros3.go "../tmp/zeros3-ma56-$q"
 ) >"raw/qualify-$q.txt" 2>&1
 grep -oE 'MA56(KEY|SAVE|PLAN|FLOOR|PREFIX) .*' "raw/qualify-$q.txt" | awk '!seen[$0]++' >"raw/qualify-$q.receipt"
 for f in raw/native-stock.receipt raw/extended-baseline.receipt raw/prefix-exact-stock.receipt;do
  while IFS= read -r exact;do grep -qFx "$exact" "raw/qualify-$q.receipt";done <"$f"
 done
done
