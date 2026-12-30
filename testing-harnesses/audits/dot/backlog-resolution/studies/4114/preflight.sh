#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
w=$(mktemp -d "$base/zs-native-stage-tmp/fasta4114.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4088/producer.py "$w/unmasked" "$base/zs-genomic4088" >"$w/unmasked.json";cmp studies/4088/out/result.json "$w/unmasked.json"
python studies/4094/experiment.py "$w/masked" "$base/zs-genomic4094" >"$w/masked.json";cmp studies/4094/out/result.json "$w/masked.json"
export ZS4114_UNMASKED="$w/unmasked" ZS4114_MASKED="$w/masked"
{ printf 'package main\nimport("crypto/sha256";"encoding/binary";"fmt";"math")\n';cat studies/4114/implementation.go.txt; } >"$w/codec.go"
cp studies/4114/regression_test.go "$w/";(cd "$w";go test -v codec.go regression_test.go)
