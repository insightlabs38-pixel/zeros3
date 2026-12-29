#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-sparse3345.sh
dest="$base/zs-mm3351";mkdir -p "$dest"
if python - "$dest" <<'PY'
import json,pathlib,hashlib,sys
p=pathlib.Path(sys.argv[1]);m=json.load(open('studies/3351/out/result.json'))
for r in m['receipts']:
 f=p/r['file'];assert f.is_file() and hashlib.sha256(f.read_bytes()).hexdigest()==r['sha']
PY
then exit 0;fi
python studies/3351/producer.py "$base/zs-sparse3345" "$dest" > "$dest/manifest.json"
cmp "$dest/manifest.json" studies/3351/out/result.json
