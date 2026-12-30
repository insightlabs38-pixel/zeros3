#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local
w=$(mktemp -d "$base/zs-native-stage-tmp/proj4036.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4036/ids.py "$base/zs-dot.xdz0Ui/toolchain/go/src" >"$w/ids.json";test "$(sha256sum "$w/ids.json"|cut -d' ' -f1)" = f0eb3975a3dc4638aec9d8245d83019fd1aafcff2bacb7483e5a153b35016185
go build -o "$w/model" studies/4035/experiment.go
for rep in 1 2 3;do for arm in dense map compact pages;do GOMAXPROCS=2 GOGC=90 "$w/model" "$arm" "$w/ids.json";done;done
