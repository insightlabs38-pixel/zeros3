#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d "$base/zs-3978-replay.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/sqlalchemy" "$w/django"
python - "$w" <<'PY'
import json,sys,urllib.request,pathlib,hashlib
root=pathlib.Path(sys.argv[1])
for stem,study in [('sqlalchemy',3975),('django',3977)]:
 for x in json.load(open(f'studies/{study}/out/vendor.json')):
  p=root/stem/x['file'];b=urllib.request.urlopen(x['url'],timeout=90).read();assert len(b)==x['bytes'] and hashlib.sha256(b).hexdigest()==x['sha256'];p.write_bytes(b)
PY
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/cdc.go"
cp studies/3978/experiment.go "$w/experiment.go"
(cd "$w";go run cdc.go experiment.go "$w/sqlalchemy" "$w/django" "$w") >"$w/result.json"
python studies/3978/compare.py studies/3978/out/result.json "$w/result.json"
