#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/nar-listing-scratch.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3590/driver.go.txt >"$w/writer.go"
sed '/^func(s \*Store)VolumeOpenNAR/d' studies/3546/nar.go.txt >>"$w/writer.go"
cat studies/3589/listing.go.txt studies/3593/scratch.go.txt >>"$w/writer.go"
cp studies/3593/driver_test.go "$w/"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v writer.go driver_test.go) >studies/3593/out/panel.txt 2>&1
