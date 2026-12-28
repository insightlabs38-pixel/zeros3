#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
root="$base/zs-tiff-float3097"
if ! test -d "$root";then /usr/bin/python3 studies/3097/float-producer.py "$root" > "$base/zs-tiff-float3097-receipt.json";cmp studies/3097/out/result.json "$base/zs-tiff-float3097-receipt.json";fi
python - "$root" <<'PY'
import pathlib,hashlib,json,sys
for r in json.load(open('studies/3097/out/result.json')):
 p=pathlib.Path(sys.argv[1])/r['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
