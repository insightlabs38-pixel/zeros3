#!/bin/bash
set -euo pipefail
repo=${1:?repository}
audit=${2:?audit evidence root}
pin=${3:-7a97e801e273c9a56317590a25b14cfd5549bb70}
mkdir -p full/{stock,combined} raw
for v in stock combined; do
 git -C "$repo" archive "$pin" | tar -xf - -C "full/$v"
 cp "variants/$v/zeros3.go" "full/$v/"
 cp "$audit/LR29/code/"{native_test,store_test}.go "full/$v/"
 cp "$audit/LR28/code/"{parse_test,signed_test}.go "full/$v/"
 cp code/{meta_test,store_trace_test}.go "full/$v/"
 (cd "full/$v"; go test -v -count=1 -timeout 6m -run '^TestMA41StoreTrace$' .) >"raw/store-$v.log" 2>&1
done
(
 cd full/combined
 go test -race -count=1 -timeout 8m -run '^(TestMA41CanonicalWidths|TestLR29Native)$' .
 go test -v -count=1 -timeout 6m -run '^(TestLR28SignedArchives|TestZstdReachIsAStoreFeature)$' .
 go build -trimpath -o ../../tmp/ma41-engine zeros3.go
 sha256sum zeros3.go
) >raw/qualify.log 2>&1
