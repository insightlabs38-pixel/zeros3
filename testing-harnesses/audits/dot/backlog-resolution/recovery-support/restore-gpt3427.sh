#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-extfs3384.sh
bash recovery-support/restore-sfdisk3426.sh
if python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])/'zs-gpt3427';r=json.load(open('studies/3427/out/result.json'))
for x in r['receipts']:
 p=d/x['file'];assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha']
PY
then exit 0;fi
python studies/3427/producer.py "$base" > "$base/zs-gpt3427/reproduced.json";cmp "$base/zs-gpt3427/reproduced.json" studies/3427/out/result.json
