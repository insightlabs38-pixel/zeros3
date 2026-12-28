#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-tiff-nodata3114"
if ! test -d "$root";then /usr/bin/python3 studies/3114/nodata-producer.py "$root" > "$base/zs-tiff-nodata3114-receipt.json";cmp studies/3114/out/result.json "$base/zs-tiff-nodata3114-receipt.json";fi
python - "$root" <<'PY'
import pathlib,hashlib,json,sys
for r in json.load(open('studies/3114/out/result.json')):
 p=pathlib.Path(sys.argv[1])/r['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
