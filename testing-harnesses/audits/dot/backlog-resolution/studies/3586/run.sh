#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/xz-envelope-standalone.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3586/driver.go.txt >"$w/writer.go"
sed -n '/^type backlogXZReceipt3576 struct/,$p' studies/3576/stock_oracle_test.go >>"$w/writer.go"
cp studies/3576/regression_test.go "$w/driver_test.go"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v writer.go driver_test.go) > studies/3586/out/panel.txt 2>&1
