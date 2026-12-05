#!/bin/bash
set -euo pipefail
for k in period paged-period;do
  variant=stock
  if [ "$k" = paged-period ];then variant=paged;fi
  mkdir -p "variants/$k"
  cp base/go.mod code/period_gate_test.go "variants/$variant/anchor_test.go" "variants/$k/"
  if [ "$k" = paged-period ];then cp code/paged_budget_test.go "variants/$k/";fi
  python3 code/period.py "variants/$variant/zeros3.go" "variants/$k/zeros3.go"
  (cd "variants/$k";gofmt -w *.go;go test -c -o "../../tmp/$k.test")
  "tmp/$k.test" -test.v -test.run '^TestLR35' >"raw/exact-$k.txt"
  diff -u <(grep -o 'LR35ANCHOR .*' raw/exact-stock.txt) <(grep -o 'LR35ANCHOR .*' "raw/exact-$k.txt")
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "variants/$k/zeros3.go" >"patches/$k.patch" || [ "$?" = 1 ]
  cp base/zeros3.go patch-check/zeros3.go
  (cd patch-check;git apply --check "../patches/$k.patch";git apply "../patches/$k.patch";cmp zeros3.go "../variants/$k/zeros3.go";sha256sum zeros3.go)
done
