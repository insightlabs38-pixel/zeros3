#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
root="$base/zs-geotiff3092"
if ! test -d "$root";then /usr/bin/python3 studies/3092/geotiff-producer.py "$root" > "$base/zs-geotiff3092-receipt.json";cmp studies/3092/out/result.json "$base/zs-geotiff3092-receipt.json";fi
python - "$root" <<'PY'
import pathlib,hashlib,json,sys
for r in json.load(open('studies/3092/out/result.json')):
 p=pathlib.Path(sys.argv[1])/r['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
