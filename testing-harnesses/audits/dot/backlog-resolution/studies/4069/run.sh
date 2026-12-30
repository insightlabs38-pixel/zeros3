#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
w=$(mktemp -d "$base/zs-4069.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/files";python studies/4067/producer.py "$w/files" >"$w/producer.json";cmp studies/4067/out/producer.json "$w/producer.json"
python studies/4069/manifest.py "$w/producer.json" >"$w/manifest.json";cmp studies/4069/out/manifest.json "$w/manifest.json"
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/cdc.go";cp studies/4068/experiment.go "$w/main.go";(cd "$w";go run cdc.go main.go "$w/files" "$w/manifest.json")
