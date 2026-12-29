#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/nix-wide-standalone.XXXXXX");trap 'rm -rf "$w"' EXIT
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
printf '%s\n' 'package main' 'import("bytes";"cmp";"context";"crypto/sha256";"encoding/base64";"encoding/hex";"fmt";"io";"math";"path";"slices";"sort";"strconv";"strings")' >"$w/source.go"
sed -n '/^func decodeHexSHA256(/,/^}/p' /tmp/zs-base235/zeros3.go >>"$w/source.go"
cat studies/3553/narinfo.go.txt studies/3556/closure.go.txt >>"$w/source.go";cp studies/3556/regression_test.go "$w/"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v source.go regression_test.go) >studies/3607/out/panel.txt 2>&1
