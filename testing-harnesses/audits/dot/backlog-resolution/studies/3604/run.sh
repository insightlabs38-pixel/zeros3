#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/nar-parser-scratch.XXXXXX");trap 'rm -rf "$w"' EXIT
printf '%s\n' 'package main' 'import("bytes";"cmp";"encoding/binary";"fmt";"io";"math";"os";"strings")' 'type VolumeReader struct{}' 'func(*VolumeReader)Close()error{return nil}' >"$w/reader.go"
sed '/^func(s \*Store)VolumeOpenNAR/d' studies/3546/nar.go.txt >>"$w/reader.go"
python studies/3604/variant.py >>"$w/reader.go";cp studies/3603/driver_test.go "$w/"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v reader.go driver_test.go) >studies/3604/out/panel.txt 2>&1
