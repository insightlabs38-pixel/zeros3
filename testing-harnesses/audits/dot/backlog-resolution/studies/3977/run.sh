#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d "$base/zs-3977-replay.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/wheels"
python studies/3977/acquire.py "$w/wheels" >"$w/vendor.json"
cmp studies/3977/out/vendor.json "$w/vendor.json"
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/cdc.go"
cp studies/3977/experiment.go "$w/experiment.go"
(cd "$w";go run cdc.go experiment.go "$w/wheels") >"$w/result.json"
cmp studies/3977/out/result.json "$w/result.json"
