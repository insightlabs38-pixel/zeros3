#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/xz-outer-standalone.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3595/extract.py /tmp/zs-base235/zeros3.go >"$w/owner.go"
printf '%s\n' 'package main' 'import("bufio";"bytes";"cmp";"context";"crypto/sha256";"encoding/binary";"encoding/hex";"fmt";"hash";"hash/crc32";"hash/crc64";"io";"math";"slices")' >"$w/decoder.go"
python studies/3613/variant.py >>"$w/decoder.go";cat studies/3613/outer.go.txt >>"$w/decoder.go";cp studies/3613/regression_test.go "$w/"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v owner.go decoder.go regression_test.go) >studies/3613/out/panel.txt 2>&1
