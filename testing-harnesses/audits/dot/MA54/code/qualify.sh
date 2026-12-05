#!/bin/bash
set -euo pipefail
repo=${1:?repository}
read -ra choices <raw/selected.txt
test -n "${choices[*]}"
a=69d98be377917004bb49ebf3a91a739cac8e0fc2:testing-harnesses/audits/dot/MA53/patches/selected.patch
git -C "$repo" show "$a" >tmp/prior-selected.patch
mkdir -p tmp/composed
cp base/zeros3.go tmp/composed/
(cd tmp/composed;git apply --check ../prior-selected.patch;git apply ../prior-selected.patch)
cp code/native_test.go full/ma54_native_test.go
cp code/gate_test.go full/ma54_gate_test.go
for m in selected composed;do
 origin=base/zeros3.go
 if [ "$m" = composed ];then origin=tmp/composed/zeros3.go;fi
 python3 code/variants.py "$origin" full/zeros3.go "${choices[@]}"
 gofmt -w full/zeros3.go
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
 cp base/zeros3.go tmp/zeros3.go
 (cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$m.sha256"
 w=$(mktemp -d "$PWD/tmp/ma54-qualify.XXXXXXXX")
 cp -a tmp/fixtures/. "$w/"
 (
  cd full
  MA54_STORE="$w" go test -v -count=1 -timeout 9m -run '^TestMA54(Catalog|Compaction|CompactionDescriptor|JournalSuffix|RootPairs|StreamGateBoundary)$|^TestC15SimilarityRunGeometry$|^TestAuthoritySimilarity(RunLookup|RunCorruption|Stage|Refresh|SnapshotPinsAndReactivation|PublicationRecovery|Compaction|QueryBoundsResidentDirectories)$'
  if [ "$m" = composed ];then
   MA54_STORE="$w" go test -race -count=1 -timeout 8m -run '^TestMA54(Catalog|Compaction|CompactionDescriptor|JournalSuffix|RootPairs|StreamGateBoundary)$|^TestC15SimilarityRunGeometry$|^TestAuthoritySimilarityRefresh$'
  fi
  go build -trimpath -o "../tmp/zeros3-ma54-$m" zeros3.go
  sha256sum zeros3.go "../tmp/zeros3-ma54-$m"
 ) >"raw/qualify-$m.txt" 2>&1
 rm -rf -- "$w"
 grep -oE 'MA54(CAT|TAIL|JOURNAL|REFUSE|PAIRS) .*' "raw/qualify-$m.txt" >"raw/native-$m.receipt"
 cmp raw/native-stock.receipt "raw/native-$m.receipt"
done
