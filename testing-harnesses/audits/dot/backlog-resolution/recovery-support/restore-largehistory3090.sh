#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-tiledb-largehistory3090"
if ! test -d "$root";then PYTHONPATH="$base/zs-tiledb2918" python studies/3090/large-history-producer.py "$root" "$base/zs-tiledb-largegeneric3079" > "$base/zs-tiledb-largehistory3090-receipt.json";fi
python - "$root" <<'PY'
import pathlib,hashlib,json,sys
for r in json.load(open('studies/3090/out/result.json')):
 t=r['timestamp'];p=list((pathlib.Path(sys.argv[1])/'__meta').glob(f'__{t}_{t}_*'));assert len(p)==1
 b=p[0].read_bytes();assert len(b)==r['wire'] and hashlib.sha256(b).hexdigest()==r['wire_sha']
print('preserved exact two large metadata revisions')
PY
