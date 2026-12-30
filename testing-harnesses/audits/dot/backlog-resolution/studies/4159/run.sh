#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
bash studies/4151/acquire.sh "$base/zs-meshopt4151"
w=$(mktemp -d "$base/zs-native-stage-tmp/meshrecipe4159.XXXXXX");trap 'rm -rf "$w"' EXIT
node studies/4158/producer.mjs "$base/zs-meshopt4151" "$w" >"$w/manifest.json";cmp studies/4158/out/fixture-manifest.json "$w/manifest.json"
set +e
python studies/4159/experiment.py "$w" >studies/4159/out/result.json 2>studies/4159/out/error.txt
x=$?;set -e;echo "$x" >studies/4159/out/qualification.exit;exit "$x"
