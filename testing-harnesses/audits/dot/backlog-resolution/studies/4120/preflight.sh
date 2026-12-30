#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-resume/cache PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor" PYTHONDONTWRITEBYTECODE=1
w=$(mktemp -d /tmp/fasta-import4120.XXXXXX);trap 'rm -rf "$w"' EXIT
python studies/4088/producer.py "$w/unmasked" "$base/zs-genomic4088" > "$w/unmasked.json";cmp studies/4088/out/result.json "$w/unmasked.json"
python studies/4094/experiment.py "$w/masked" "$base/zs-genomic4094" > "$w/masked.json";cmp studies/4094/out/result.json "$w/masked.json"
cp studies/4120/preflight_test.go.txt "$w/preflight_test.go"
sed '/^\/\/ FileTreeImportExactFASTA creates/,$d' studies/4120/implementation.go.txt >> "$w/preflight_test.go"
export ZS4120_INPUT="$w"
go test -v "$w/preflight_test.go" -run '^TestExactFASTAParser4120$' > studies/4120/out/preflight.txt 2> studies/4120/out/preflight-error.txt || { rc=$?;echo "$rc" > studies/4120/out/preflight.exit;exit "$rc"; };echo 0 > studies/4120/out/preflight.exit
