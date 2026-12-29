#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-qemu-normal3369.sh
if python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])/'zs-vmdk3379'
for r in json.load(open('studies/3379/out/result.json'))['receipts']:
 p=d/r['file'];assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
then exit 0;fi
python studies/3379/normalize.py "$base" > "$base/zs-vmdk3379/reproduced.json"
cmp "$base/zs-vmdk3379/reproduced.json" studies/3379/out/result.json
