#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-file-reference3138"
if ! test -d "$root";then python studies/3138/file-reference-model.py "$root" "$base/zs-cog-history3110" >"$base/zs-file-reference3138-receipt.json";cmp studies/3138/out/result.json "$base/zs-file-reference3138-receipt.json";fi
python - "$root" <<'PY'
import pathlib,json,hashlib,sys
for x in json.load(open('studies/3138/out/result.json'))['modes']:
 p=pathlib.Path(sys.argv[1])/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha']
PY
