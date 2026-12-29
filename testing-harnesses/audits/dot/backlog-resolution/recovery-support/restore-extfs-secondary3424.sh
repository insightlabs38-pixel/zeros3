#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-extfs-inline3417.sh
if python - "$base" <<'PY'
import hashlib,json,pathlib,sys
d=pathlib.Path(sys.argv[1])/'zs-ext-inline-secondary3424';r=json.load(open('studies/3424/out/result.json'));p=d/'secondary.img';assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
then exit 0;fi
python studies/3424/secondary.py "$base" > "$base/zs-ext-inline-secondary3424/reproduced.json";cmp "$base/zs-ext-inline-secondary3424/reproduced.json" studies/3424/out/result.json
