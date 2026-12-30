#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
w=$(mktemp -d "$base/zs-4068.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/files";jar="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$jar";then jar="$w/orc-tools-2.3.1-uber.jar";python studies/4045/acquire.py "$jar" >"$w/vendor.json";cmp studies/4045/out/vendor.json "$w/vendor.json";fi
python studies/4068/producer.py "$w/files" "$jar" >"$w/manifest.json";cmp studies/4068/out/producer.json "$w/manifest.json"
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/cdc.go";cp studies/4068/experiment.go "$w/main.go";(cd "$w";go run cdc.go main.go "$w/files" "$w/manifest.json")
