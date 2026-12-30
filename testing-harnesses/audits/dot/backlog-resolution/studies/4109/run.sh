#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-pysam4097-vendor"
w=$(mktemp -d "$base/zs-native-stage-tmp/tabix4109.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4109/witness.py "$w/input" "$base/zs-tabix4097/dm6.ncbiRefSeq.gtf.gz" >"$w/witness.json";if test -f studies/4109/out/witness.json;then cmp studies/4109/out/witness.json "$w/witness.json";else cp "$w/witness.json" studies/4109/out/witness.json;fi
cp studies/4109/geometry{,_test}.go "$w/";(cd "$w";go test -v geometry.go geometry_test.go)
