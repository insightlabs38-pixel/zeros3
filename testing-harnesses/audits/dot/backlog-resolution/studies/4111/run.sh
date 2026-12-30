#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
w=$(mktemp -d "$base/zs-native-stage-tmp/fasta4111.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4094/experiment.py "$w/input" "$base/zs-genomic4094" >"$w/manifest.json";cmp studies/4094/out/result.json "$w/manifest.json"
cp studies/4111/range{,_test}.go "$w/";export ZS4111_INPUT="$w/input"
(cd "$w";go test -v range.go range_test.go)
