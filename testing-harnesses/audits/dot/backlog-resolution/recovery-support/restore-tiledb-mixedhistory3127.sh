#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-tiledb-mixedhistory3127"
if ! test -d "$root";then PYTHONPATH="$base/zs-tiledb2918" python studies/3127/mixed-history-producer.py "$root" "$base/zs-tiledb-metascale2939" > "$base/zs-tiledb-mixedhistory3127-receipt.json";fi
python - "$root" <<'PY'
import pathlib,json,hashlib,sys
for x in json.load(open('studies/3127/out/result.json')):
 t=x['timestamp'];p=list((pathlib.Path(sys.argv[1])/'__meta').glob(f'__{t}_{t}_*'));assert len(p)==1 and hashlib.sha256(p[0].read_bytes()).hexdigest()==x['wire_sha']
PY
