#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-vmdk3379-pinned.sh
if python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])/'zs-vmdk3381';r=json.load(open('studies/3381/out/result.json'))
for name,key in [('base.vmdk','parent_wire_sha'),('child.vmdk','child_wire_sha')]:
 p=d/name;assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r[key]
PY
then exit 0;fi
mkdir -p "$base/zs-vmdk3381"
python studies/3381/parent.py "$base" > "$base/zs-vmdk3381/reproduced.json"
cmp "$base/zs-vmdk3381/reproduced.json" studies/3381/out/result.json
