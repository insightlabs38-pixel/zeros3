#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/android-standalone.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3585/driver.go.txt studies/3540/crc.go.txt studies/3583/writer.go.txt >"$w/writer.go"
cp studies/3585/driver_test.go "$w/"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v writer.go driver_test.go) > studies/3585/out/panel.txt 2>&1
