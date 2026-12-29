#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
w=$(mktemp -d "$base/zs-4003.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/files"
python studies/4003/producer.py "$w/files" >"$w/producer.json"
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/cdc.go"
cp studies/4003/experiment.go "$w/main.go"
(cd "$w";go run cdc.go main.go "$w/files" "$w/producer.json") >"$w/result.json"
python - "$w/producer.json" "$w/result.json" <<'PY'
import sys,json,hashlib
p=json.load(open(sys.argv[1]));r=json.load(open(sys.argv[2]));print(json.dumps({'producer':p,'results':r},sort_keys=True,separators=(',',':')))
PY
