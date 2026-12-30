#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d /tmp/gzip4123.XXXXXX);trap 'rm -rf "$w"' EXIT
cp studies/4123/flate.go.txt "$w/flate.go";go build -o "$w/flate" "$w/flate.go"
python studies/4123/experiment.py "$base/zs-genomic4088" "$w/flate" > studies/4123/out/result.json
echo 0 > studies/4123/out/qualification.exit
