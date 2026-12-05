#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
style=${2:-combined}
mkdir -p variants/selected full
cp variants/combined/zeros3.go variants/selected/
if [[ "$style" == rolling || "$style" == counts ]];then
 python3 code/window.py variants/selected/zeros3.go "$style" variants/selected/zeros3.go
 gofmt -w variants/selected/zeros3.go
fi
git -C "$repo" archive "$pin" | tar -xf - -C full
cp variants/selected/zeros3.go full/
cp code/{frame_test,holdout_test,window_oracle_test,signed_delta_test}.go full/
(
 cd full
 go test -v -count=1 -timeout 10m -run '^(TestMA43Exact|TestMA43MultiBaseHoldout|TestMA43WindowOracle|TestMA43SignedArchive|TestXDeltaRoundTripAndRejection|TestDF25ResidualRoundTrip|TestDF25ResidualNeverLarger|TestDF25FeatureFence|TestDF25NativeLifecycle|TestDF29LZRCFrameRoundTrip)$' .
 go test -race -count=1 -timeout 10m -run '^TestMA43(Exact|MultiBaseHoldout|WindowOracle)$' .
 go build -trimpath -o ../tmp/ma43-engine zeros3.go
 sha256sum zeros3.go
)>raw/qualify.log 2>&1
