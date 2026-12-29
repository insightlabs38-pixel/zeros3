#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d "$base/zs-3992-replay.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/cdc.go"
cp studies/3990/extract-wheel.go "$w/main.go"
(cd "$w";go build -o wheel-cdc cdc.go main.go)
python studies/3990/acquire.py "$w/wheels" "$w/wheel-cdc" >"$w/raw.json"
python studies/3990/analyze.py "$w/raw.json" >"$w/recheck.json"
cmp studies/3990/out/result.json "$w/recheck.json"
python studies/3992/analyze.py "$w/raw.json"
