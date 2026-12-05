#!/bin/bash
set -euo pipefail
m=$(cat raw/selected.txt)
test -n "$m"
cp code/native_test.go full/lr36_native_test.go
cp code/crc_test.go full/lr36_crc_test.go
cp code/legacy_test.go full/lr36_legacy_test.go
cp code/integrity_test.go full/lr36_integrity_test.go
python3 code/variants.py base/composed.go full/zeros3.go "$m"
gofmt -w full/zeros3.go
for q in selected df39-composed;do
 orig=base/composed.go
 if [ "$q" = df39-composed ];then orig=base/zeros3.go;fi
 diff -u --label a/zeros3.go --label b/zeros3.go "$orig" full/zeros3.go >"patches/$q.patch" || [ "$?" = 1 ]
 mkdir -p "tmp/patch-$q";cp "$orig" "tmp/patch-$q/zeros3.go"
 (cd "tmp/patch-$q";git apply --check "../../patches/$q.patch";git apply "../../patches/$q.patch";cmp zeros3.go ../../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$q.sha256"
done
(
 cd full
 go test -v -count=1 -timeout 8m -run '^TestLR36|^TestMA54(Compaction|CompactionDescriptor|StreamGateBoundary)$|^TestC15SimilarityRunGeometry$|^TestAuthoritySimilarity(RunLookup|RunCorruption|Stage|Refresh|SnapshotPinsAndReactivation|PublicationRecovery|Compaction)$'
 go test -race -count=1 -timeout 8m -run '^TestLR36|^TestMA54(Compaction|CompactionDescriptor|StreamGateBoundary)$|^TestAuthoritySimilarity(Compaction|Refresh)$'
 go build -trimpath -o ../tmp/lr36-selected-engine zeros3.go
 sha256sum zeros3.go ../tmp/lr36-selected-engine
)>raw/qualify.txt 2>&1
grep -oE '(LR36(BAND|REFUSE)|MA54(TAIL|REFUSE)) .*' raw/qualify.txt >raw/native-selected.receipt
cmp raw/native-stock.receipt raw/native-selected.receipt
grep -oE 'LR36LEGACY .*' raw/native-stock.txt >raw/legacy-stock.receipt
grep -oE 'LR36LEGACY .*' raw/qualify.txt >raw/legacy-selected.receipt
cmp raw/legacy-stock.receipt raw/legacy-selected.receipt
