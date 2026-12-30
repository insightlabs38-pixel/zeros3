#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/pg4909syntax.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;cat studies/4909/implementation.go.txt; } >"$w/pg.go"
"$base/zs-dot.xdz0Ui/toolchain/go/bin/gofmt" "$w/pg.go" > /dev/null
