#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/bcj-stream-standalone.XXXXXX");trap 'rm -rf "$w"' EXIT
printf '%s\n' 'package main' 'import("encoding/binary";"fmt";"io")' >"$w/decoder.go";cat studies/3614/bcj-stream.go.txt >>"$w/decoder.go";cp studies/3614/regression_test.go "$w/"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v decoder.go regression_test.go) >studies/3614/out/panel.txt 2>&1
