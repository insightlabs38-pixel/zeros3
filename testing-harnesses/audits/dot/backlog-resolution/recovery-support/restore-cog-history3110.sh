#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-cog-history3110"
if ! test -d "$root";then python studies/3110/cog-history.py "$root" "$base/zs-cog3062" > "$base/zs-cog-history3110-receipt.json";cmp studies/3110/out/result.json "$base/zs-cog-history3110-receipt.json";fi
python - "$root" <<'PY'
import pathlib,hashlib,json,sys
for r in json.load(open('studies/3110/out/result.json')):
 p=pathlib.Path(sys.argv[1])/r['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
