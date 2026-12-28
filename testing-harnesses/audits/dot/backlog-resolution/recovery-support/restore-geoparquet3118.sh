#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-geoparquet3118";oracle="$base/zs-geoparquet3119-oracle.json"
if ! test -d "$root";then python studies/3118/geoparquet-producer.py "$root" "$base/zs-cog3062/input.dat" >"$base/zs-geoparquet3118-receipt.json";cmp studies/3118/out/result.json "$base/zs-geoparquet3118-receipt.json";fi
if ! test -s "$oracle";then /usr/bin/python3 studies/3119/ogr-wkb-oracle.py "$root/geometry.wkbframes" >"$oracle";fi
python - "$root" "$oracle" <<'PY'
import pathlib,json,hashlib,sys
for x in json.load(open('studies/3118/out/result.json'))['sources']:
 p=pathlib.Path(sys.argv[1])/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha']
assert hashlib.sha256(pathlib.Path(sys.argv[2]).read_bytes()).hexdigest()==json.load(open('studies/3119/out/receipt.json'))['sha256']
PY
