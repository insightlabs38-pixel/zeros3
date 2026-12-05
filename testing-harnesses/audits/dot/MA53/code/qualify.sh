#!/bin/bash
set -euo pipefail
m=${1:-selected}
case "$m" in
 selected) read -ra changes <raw/selected.txt;;
 all-six) changes=(scope cost sorted ordinal write read);;
 *) changes=("$m");;
esac
test -n "${changes[*]}"
cp code/stock.txt full/ma53_adapter_test.go
for x in "${changes[@]}";do
 if [ "$x" = ordinal ]; then cp code/ordinal.txt full/ma53_adapter_test.go;fi
done
cp code/native_test.go full/ma53_native_test.go
cp code/virtual_test.go full/ma53_virtual_test.go
cp code/long_test.go full/ma53_long_test.go
cp code/dir_file_test.go full/ma53_dir_file_test.go
python3 code/variants.py base/zeros3.go full/zeros3.go "${changes[@]}"
gofmt -w full/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$m.patch" || [ "$?" = 1 ]
cp base/zeros3.go tmp/zeros3.go
(cd tmp;git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go)>raw/selected-patch.sha256
(
 cd full
 go test -v -count=1 -timeout 9m -run '^TestMA53|^TestC15SimilarityRunGeometry$|^TestAuthoritySimilarity(RunLookup|RunCorruption|Stage|Refresh|MultipartAndCopy|PublicationRecovery|Compaction|QueryBoundsResidentDirectories)$|^TestAuthorityCopyAndRestoreOfBodyOnlyContent$'
 go test -race -count=1 -timeout 8m -run '^TestMA53|^TestAuthorityCopyAndRestoreOfBodyOnlyContent$|^TestC15SimilarityRunGeometry$'
 go build -trimpath -o "../tmp/zeros3-ma53-$m" zeros3.go
 sha256sum zeros3.go "../tmp/zeros3-ma53-$m"
)>raw/qualify.txt 2>&1
grep -oE 'MA53(COST|POST|NATIVE|VIRTUAL) .*' raw/qualify.txt >raw/native-selected.receipt
cmp raw/native-stock.receipt raw/native-selected.receipt
