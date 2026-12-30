#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$base/zs-native-stage-tmp/int4079.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4079/generate.py >"$w/witness.json";cmp studies/4079/out/witness.json "$w/witness.json"
{ printf 'package main\nimport("encoding/binary";"fmt";"io";"math")\n'; sed -n '/^type orcIntCursor struct/,/^\/\/ ReadORCIntegerRowGroup/{ /^\/\/ ReadORCIntegerRowGroup/d;p;}' studies/4076/implementation.go.txt; } >"$w/codec.go"
cp studies/4079/regression_test.go "$w/"
(cd "$w";go test -v codec.go regression_test.go)
