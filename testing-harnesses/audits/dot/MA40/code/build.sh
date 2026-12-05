#!/bin/bash
set -euo pipefail
for v in stock eager compact seq writer known combined; do
 cp code/{ownership_test.go,tail_test.go} "variants/$v/"
 (cd "variants/$v"; go test -c -o "$v.test")
done
