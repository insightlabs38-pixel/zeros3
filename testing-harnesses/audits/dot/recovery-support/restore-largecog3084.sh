#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-cog-multipart3084"
if ! test -d "$root";then PYTHONPATH="$base/zs-tiledb2918" python studies/3084/large-cog-producer.py "$root" "$base/zs-tiledb-lifecycle2920/sparse" >"$base/zs-cog-multipart3084-receipt.json";cmp studies/3084/out/result.json "$base/zs-cog-multipart3084-receipt.json";fi
python - "$root" <<'PY'
import pathlib,hashlib,json,sys
r=json.load(open('studies/3084/out/result.json'));p=pathlib.Path(sys.argv[1])/r['file'];b=p.read_bytes();assert len(b)==r['wire'] and hashlib.sha256(b).hexdigest()==r['wire_sha'];print('preserved exact large COG source')
PY
