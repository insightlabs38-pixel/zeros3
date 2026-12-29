#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-extfs-xattrs3403.sh
if python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])/'zs-ext-update3408';r=json.load(open('studies/3408/out/result.json'));p=d/'updated.img';assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
then exit 0;fi
python studies/3408/producer.py "$base" > "$base/zs-ext-update3408/reproduced.json"
cmp "$base/zs-ext-update3408/reproduced.json" studies/3408/out/result.json
