#!/bin/bash
set -euo pipefail
m=$(cat raw/native-contender.txt)
test "$m" = unroll
cmp raw/native-stock.receipt "raw/native-$m.receipt"
mkdir -p patches patch-check
for k in skip unroll fast b16 b128 combined paged;do
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "variants/$k/zeros3.go" >"patches/$k.patch" || [ "$?" = 1 ]
 cp base/zeros3.go patch-check/zeros3.go
 (cd patch-check;git apply --check "../patches/$k.patch";git apply "../patches/$k.patch";cmp zeros3.go "../variants/$k/zeros3.go";sha256sum zeros3.go)
done >raw/patch-verify.txt
cp "variants/$m/zeros3.go" full/
(
 cd full
 MA50_CLONE_REBASE="$LR35_WIDE" go test -race -count=1 -timeout 7m -run '^TestMA49Best$|^TestLR34WidePlan$|^TestMA50RebaseReceipt$/^true$|^TestAuthorityWindowedDelta$'
 go build -trimpath -o ../tmp/lr35-unroll-engine zeros3.go
 sha256sum zeros3.go ../tmp/lr35-unroll-engine
)>raw/qualify.txt 2>&1
(
 cd variants/paged
 go test -race -count=1 -timeout 6m -run '^TestLR35(ExactAnchors|PagedBudget)$'
 go build -trimpath -o ../../tmp/lr35-paged-engine zeros3.go
 sha256sum zeros3.go ../../tmp/lr35-paged-engine
)>raw/paged-qualify.txt 2>&1
