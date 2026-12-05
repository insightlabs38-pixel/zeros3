#!/bin/bash
set -euo pipefail
repo=${1:?repository}
read -ra choices <raw/selected.txt;test -n "${choices[*]}"
a=c3c4c4f9976c3fc9d68783bc1e85d8db5291bf3e:testing-harnesses/audits/dot/LR36/patches/df39-composed.patch
git -C "$repo" show "$a" >tmp/lr36-selected.patch
mkdir -p tmp/composed
cp base/zeros3.go tmp/composed/
(cd tmp/composed;git apply --check ../lr36-selected.patch;git apply ../lr36-selected.patch)
cp code/native_test.go full/ma55_native_test.go
cp code/failure_test.go full/ma55_failure_test.go
rm -f full/ma55_merge_test.go
for option in "${choices[@]}";do if [ "$option" = merge ];then cp code/merge_test.go full/ma55_merge_test.go; fi; done
affected='^TestMA55|^TestAuthoritySimilarity(HotPostingsAcrossRuns|QueryBoundsResidentDirectories|UsesScopedAliasForIndexedDiscovery|IndexedCandidatesScopeAndFallback|Stage|Refresh|SnapshotPinsAndReactivation|PublicationRecovery|Compaction|PhysicalMaintenance|PrunePreservesCurrentAcrossInterruption|RunCorruption|IndexInventory)$'
for q in selected composed;do
 origin=base/zeros3.go
 if [ "$q" = composed ];then origin=tmp/composed/zeros3.go;fi
 python3 code/variants.py "$origin" full/zeros3.go "${choices[@]}"
 gofmt -w full/zeros3.go
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$q.patch" || [ "$?" = 1 ]
 cp base/zeros3.go tmp/zeros3.go
 (cd tmp;git apply --check "../patches/$q.patch";git apply "../patches/$q.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$q.sha256"
 (
  cd full
  go test -v -count=1 -timeout 9m -run "$affected"
  if [ "$q" = composed ];then go test -race -count=1 -timeout 8m -run '^TestMA55|^TestAuthoritySimilarity(HotPostingsAcrossRuns|Refresh|PublicationRecovery)$';fi
  go build -trimpath -o "../tmp/zeros3-ma55-$q" zeros3.go
  sha256sum zeros3.go "../tmp/zeros3-ma55-$q"
 ) >"raw/qualify-$q.txt" 2>&1
 grep -oE 'MA55(TOMB|CAT|QUERY|REFUSE) .*' "raw/qualify-$q.txt" >"raw/native-$q.receipt"
 cmp raw/native-stock.receipt "raw/native-$q.receipt"
done
