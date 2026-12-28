#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-parquet-anchored3147"
if ! test -d "$root";then python studies/3147/anchored-rowgroups.py "$root" "$base/zs-cog3062/input.dat" >"$base/zs-parquet-anchored3147-receipt.json";cmp studies/3147/out/result.json "$base/zs-parquet-anchored3147-receipt.json";fi
python - "$root" <<'PY'
import pathlib,json,hashlib,sys
for x in json.load(open('studies/3147/out/result.json')):
 p=pathlib.Path(sys.argv[1])/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha']
PY
