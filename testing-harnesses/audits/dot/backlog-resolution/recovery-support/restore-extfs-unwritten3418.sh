#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-extfs3384.sh
if python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])/'zs-ext-unwritten3418';r=json.load(open('studies/3418/out/result.json'))
for name,key in [('unwritten.img','wire_sha'),('unwritten-nonzero.img','controlled_sha')]:
 p=d/name;assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r[key]
PY
then exit 0;fi
python studies/3418/producer.py "$base" > "$base/zs-ext-unwritten3418/reproduced.json";cmp "$base/zs-ext-unwritten3418/reproduced.json" studies/3418/out/result.json
