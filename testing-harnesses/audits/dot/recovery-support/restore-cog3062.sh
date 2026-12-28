#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
root="$base/zs-cog3062"
if test -d "$root";then
 python - "$root" <<'PY'
import pathlib,json,hashlib,sys
p=pathlib.Path(sys.argv[1]);r=json.load(open('studies/3062/out/result.json'))
for x in r:
 b=(p/x['file']).read_bytes();assert len(b)==x['wire_bytes'] and hashlib.sha256(b).hexdigest()==x['wire_sha']
print('preserved exact COG sources')
PY
else
 test "$(gdalinfo --version | cut -d' ' -f2 | tr -d ',')" = 3.10.3
 PYTHONPATH="$base/zs-tiledb2918" python studies/3062/cog-producer.py "$root" "$base/zs-tiledb-lifecycle2920/sparse" >"$base/zs-cog3062-replay-receipt.json"
 cmp studies/3062/out/result.json "$base/zs-cog3062-replay-receipt.json"
fi
