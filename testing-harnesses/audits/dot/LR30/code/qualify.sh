#!/bin/bash
set -euo pipefail
for ((i=0;i<200;i++)); do
 if grep -qx PASS raw/sparse-policy.log 2>/dev/null || grep -q 'PASS: TestLR30SparsePilot' raw/joint-policy.log 2>/dev/null; then break; fi
 if grep -qE '^FAIL|build failed' raw/sparse-policy.log 2>/dev/null; then exit 3; fi
 sleep 2
done
if ! grep -qx PASS raw/sparse-policy.log 2>/dev/null; then grep -q 'PASS: TestLR30SparsePilot' raw/joint-policy.log; fi
cp code/parse_price_test.go variants/mixed/
(
 cd variants/mixed
 go test -c -o parse-price.test
)
mkdir -p raw/parse-price
for i in 1 2 3; do
 order=(stock select1in7); if ((i==2)); then order=(select1in7 stock); fi
 for m in "${order[@]}";do
  variants/mixed/parse-price.test -test.run '^$' -test.bench "^BenchmarkLR30SelectionParse$/^.*$/^$m$" -test.benchmem -test.benchtime=3x -test.cpu=3 >"raw/parse-price/$i.$m.log"
 done
done
(
 cd full
 go test -race -count=1 -v -timeout 8m -run '^TestLR30MixedConstruction$' .
 go test -count=1 -v -timeout 5m -run '^TestZstdReachIsAStoreFeature$' .
 go build -trimpath -o ../tmp/lr30-engine zeros3.go
 sha256sum zeros3.go
)>raw/qualify.log 2>&1
