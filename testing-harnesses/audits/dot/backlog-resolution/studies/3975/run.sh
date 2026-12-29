#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d "$base/zs-3975-replay.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/wheels"
python - "$w/wheels" <<'PY'
import json,sys,urllib.request,pathlib,hashlib
root=pathlib.Path(sys.argv[1])
for x in json.load(open("studies/3975/out/vendor.json")):
 p=root/x["file"];b=urllib.request.urlopen(x["url"],timeout=60).read();assert len(b)==x["bytes"] and hashlib.sha256(b).hexdigest()==x["sha256"];p.write_bytes(b)
PY
python studies/3975/verify_wheels.py "$w/wheels" >"$w/vendor.json";cmp studies/3975/out/vendor.json "$w/vendor.json"
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/cdc.go"
cp studies/3975/experiment.go "$w/experiment.go"
(cd "$w";go run cdc.go experiment.go "$w/wheels") >"$w/result.json"
cmp studies/3975/out/result.json "$w/result.json"
