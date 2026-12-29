#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-vhd3361.sh
bash recovery-support/restore-e2fs3383.sh
if python - "$base" <<'PY'
import json,hashlib,sys,pathlib
d=pathlib.Path(sys.argv[1])/'zs-extfs3384';m=json.load(open('studies/3384/out/result.json'))
for r in m['receipts']:
 p=d/r['file'];assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
then exit 0;fi
mkdir -p "$base/zs-extfs3384"
python studies/3384/producer.py "$base" > "$base/zs-extfs3384/reproduced.json"
cmp "$base/zs-extfs3384/reproduced.json" studies/3384/out/result.json
