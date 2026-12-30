#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local
w=$(mktemp -d "$base/zs-native-stage-tmp/proj4035.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4035/ids.py "$base/zs-dot.xdz0Ui/toolchain/go/src" >"$w/ids.json";cmp studies/4035/out/ids.json "$w/ids.json"
go build -o "$w/model" studies/4035/experiment.go
for rep in 1 2 3;do for arm in dense map compact pages;do GOMAXPROCS=2 GOGC=90 "$w/model" "$arm" "$w/ids.json";done;done
