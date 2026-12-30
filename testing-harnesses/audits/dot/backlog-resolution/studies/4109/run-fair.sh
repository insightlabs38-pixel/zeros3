#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$base/zs-native-stage-tmp/tabix4109-fair.XXXXXX");trap 'rm -rf "$w"' EXIT
cp studies/4109/geometry{,_test}.go "$w/"
(cd "$w";go test -v geometry.go geometry_test.go)
