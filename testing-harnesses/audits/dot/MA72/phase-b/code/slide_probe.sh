#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for v in stock slide;do
 mkdir -p "tmp/probe-$v"
 python3 code/candidates.py base/zeros3.go "tmp/probe-$v/full.go" "$v"
 {
  printf 'package main\nimport("io";"slices")\n'
  sed -n '/^type splBodyWindow struct {/,/^type repSpliceDecoder struct{}/p' "tmp/probe-$v/full.go" | sed '$d'
 } >"tmp/probe-$v/window.go"
 cp code/ma72_window_probe_test.go "tmp/probe-$v/"
 (cd "tmp/probe-$v"; go test -v window.go ma72_window_probe_test.go)
done
