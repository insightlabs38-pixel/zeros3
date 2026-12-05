#!/bin/bash
set -euo pipefail
cp code/long_test.go full/ma53_long_test.go
cp code/stock.txt full/ma53_adapter_test.go
python3 code/variants.py base/zeros3.go full/zeros3.go cost
gofmt -w full/zeros3.go
(cd full;go test -v -count=1 -timeout 6m -run '^TestMA53PinCacheEvictionCost$') >raw/cost-eviction.txt 2>&1
