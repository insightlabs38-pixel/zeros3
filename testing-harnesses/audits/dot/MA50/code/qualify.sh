#!/bin/bash
set -euo pipefail
repo=${1:?read-only local repo}
gitdir=$(git -C "$repo" rev-parse --absolute-git-dir)
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full tmp raw variants/selected patches patch-check
python3 code/variants.py base/zeros3.go variants/selected/zeros3.go stream reuse typed rebase
gofmt -w variants/selected/zeros3.go
for m in stream bucket reuse typed combined rebase selected;do
 p="variants/$m/zeros3.go"; [ "$m" != rebase ] || p=variants/census-rebase/zeros3.go
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "$p" >"patches/$m.patch" || [ "$?" = 1 ]
 cp base/zeros3.go patch-check/zeros3.go
 (cd patch-check; git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go "../$p";sha256sum zeros3.go)
 sha256sum "patches/$m.patch"
done >raw/patch-verify.txt
git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
cp code/{native_test.go,order_test.go,rebase_test.go} full/
rebaseFixture=$(mktemp -d "$PWD/tmp/rebase-fixture.XXXXXXXX")
for m in stock selected;do
 if [ "$m" = stock ];then a=stock;b=stock;else a=visit;b=rebase;fi
 cp "code/$a-adapter.txt" full/ma50adapter_test.go
 cp "code/census-$b.txt" full/ma50census_test.go
 cp "variants/$m/zeros3.go" full/
 (cd full;go test -c -o "../tmp/full-$m.test")
 if [ "$m" = stock ]; then
  MA50_SAVE_REBASE="$rebaseFixture" "tmp/full-stock.test" -test.v -test.count=1 -test.timeout 4m -test.run '^TestMA50RebaseReceipt$' >raw/rebase-fixture.log 2>&1
 fi
 MA50_CLONE_REBASE="$rebaseFixture" "tmp/full-$m.test" -test.v -test.count=1 -test.timeout 6m -test.run '^TestMA50' >"raw/full-$m.txt" 2>&1
 grep -oE 'MA50[A-Z]* .*' "raw/full-$m.txt" >"raw/receipts-$m.txt"
done
cmp raw/receipts-stock.txt raw/receipts-selected.txt
(
 cd full
 GIT_DIR="$gitdir" ../tmp/full-selected.test -test.v -test.count=1 -test.timeout 9m -test.run '^(TestAuthority(RevertRestoresCDC|RevertAllRefusesIncompleteNamespace|RevertAllLowersFloorAndOldBinaryReopens|StorageDiagnostics|RepFormAcrossStructuralKinds)|TestB5RevertAllKeepsPackFeature|TestFB13(LocalizedRebaseRecovery|X9RetentionReplay)|TestB9GroupedLifecycle)$'
 go test -race -count=1 -timeout 8m -run '^TestMA50|^TestAuthorityRevertAllRefusesIncompleteNamespace$'
 go build -trimpath -o ../tmp/ma50-engine zeros3.go
 sha256sum zeros3.go ../tmp/ma50-engine
)>raw/qualify.txt 2>&1
