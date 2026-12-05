#!/bin/bash
set -euo pipefail
repo=${1:?repository}
df24fixture=${2:-}
read -ra choices <raw/selected.txt
test -n "${choices[*]}"
prev=78e7f1e28853017bd9a4c782577e7a424ce2386a:testing-harnesses/audits/dot/LR37/patches/df39-prealloc.patch
git -C "$repo" show "$prev" >tmp/lr37.patch
mkdir -p tmp/lr37
cp base/zeros3.go tmp/lr37/
(cd tmp/lr37;git apply --check ../lr37.patch;git apply ../lr37.patch)
for f in native policy extra;do cp "code/${f}_test.go" "full/ma57_${f}_test.go";done
rm -f full/ma57_epoch_test.go full/ma57_layout_native_test.go
for x in "${choices[@]}";do if [ "$x" = epoch ] || [ "$x" = lazy ];then cp code/epoch_test.go full/ma57_epoch_test.go;fi;done
affected='^TestMA57|^TestDF17(SurvivorShadow|ReadMemoExact|SurvivorMaskCoversClosure|DefaultPlanUnchanged)$|^TestDF24PlanCache(Exact|Incremental|Restart|ApplyEquivalent)$|^TestDF16(PrimedRoundTrip|NativePrimedLifecycle)$'
for q in selected composed;do
 origin=base/zeros3.go
 if [ "$q" = composed ];then origin=tmp/lr37/zeros3.go;fi
 python3 code/variants.py "$origin" full/zeros3.go "${choices[@]}"
 gofmt -w full/zeros3.go
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$q.patch" || [ "$?" = 1 ]
 cp base/zeros3.go tmp/zeros3.go
 (cd tmp; git apply --check "../patches/$q.patch"; git apply "../patches/$q.patch"; cmp zeros3.go ../full/zeros3.go; sha256sum zeros3.go) >"raw/patch-$q.sha256"
 (
  cd full
  go test -v -count=1 -timeout 11m -run "$affected"
  if [ "$q" = composed ];then go test -race -count=1 -timeout 8m -run '^TestMA57|^TestDF17(SurvivorShadow|ReadMemoExact)$';fi
  go build -trimpath -o "../tmp/zeros3-ma57-$q" zeros3.go
  sha256sum zeros3.go "../tmp/zeros3-ma57-$q"
 ) >"raw/qualify-$q.txt" 2>&1
 grep -oE 'MA57(INVALID|STATE|PROBE|PLAN) .*' "raw/qualify-$q.txt" | awk '!seen[$0]++' >"raw/qualify-$q.receipt"
 cmp raw/native-stock.receipt "raw/qualify-$q.receipt"
 if [ -n "$df24fixture" ];then bash code/cli-policy.sh "$PWD/tmp/zeros3-ma57-$q" "$df24fixture" "$q";fi
done
# The occupancy-gated placement candidate is published separately, not bundled.
mkdir -p tmp/layout-standalone
cp base/zeros3.go tmp/layout-standalone/zeros3.go
(
 cd tmp/layout-standalone
 git apply --check ../../patches/layout.patch
 git apply ../../patches/layout.patch
 go build -trimpath -o ../zeros3-ma57-layout zeros3.go
 sha256sum zeros3.go ../zeros3-ma57-layout
) >raw/layout-standalone.txt 2>&1
