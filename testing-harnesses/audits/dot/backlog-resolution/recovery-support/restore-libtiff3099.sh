#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-libtiff3099"
if ! test -d "$root";then /usr/bin/python3 studies/3099/libtiff-endian-control.py "$root" >"$base/zs-libtiff3099-receipt.json";cmp studies/3099/out/result.json "$base/zs-libtiff3099-receipt.json";fi
python - "$root" <<'PY'
import pathlib,hashlib,json,sys
for r in json.load(open('studies/3099/out/result.json'))['rows']:
 p=pathlib.Path(sys.argv[1])/r['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==r['sha']
PY
