#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-geodim3122"
if ! test -d "$root";then python studies/3122/geodim-producer.py "$root" > "$base/zs-geodim3122-receipt.json";cmp studies/3122/out/result.json "$base/zs-geodim3122-receipt.json";fi
python - "$root" <<'PY'
import pathlib,json,hashlib,sys
x=json.load(open('studies/3122/out/result.json'));p=pathlib.Path(sys.argv[1])/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha']
PY
