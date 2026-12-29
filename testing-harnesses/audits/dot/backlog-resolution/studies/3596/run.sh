#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/lzma-adaptive-standalone.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3595/extract.py /tmp/zs-base235/zeros3.go >"$w/owner.go"
cat studies/3591/stock_oracle_base.go.txt studies/3596/adaptive.go.txt >"$w/stock_oracle_test.go"
cp studies/3596/regression_test.go "$w/"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v owner.go stock_oracle_test.go regression_test.go) >studies/3596/out/panel.txt 2>&1
