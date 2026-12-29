#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d "$base/zs-3987-replay.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/wheels"
python - "$w/wheels" "$base/zs-history3972-wheels" <<'PY'
import json,sys,urllib.request,pathlib,hashlib
root,cache=map(pathlib.Path,sys.argv[1:])
for x in json.load(open("studies/3977/out/vendor.json")):
 p=root/x["file"];q=cache/x["file"];b=q.read_bytes() if q.is_file() else urllib.request.urlopen(x["url"],timeout=60).read()
 assert len(b)==x["bytes"] and hashlib.sha256(b).hexdigest()==x["sha256"];p.write_bytes(b)
PY
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/cdc.go"
cp studies/3987/django.go.txt "$w/experiment.go"
(cd "$w";go run cdc.go experiment.go "$w/wheels")
