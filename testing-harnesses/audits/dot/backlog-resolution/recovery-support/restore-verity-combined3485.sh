#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-verity3476.sh
d="$base/zs-verity3476"
if python - "$d" <<'PY'
import pathlib,sys,json,hashlib
d=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3485/out/result.json'))['rows']:
 p=d/r['combined_file'];assert p.is_file()and hashlib.sha256(p.read_bytes()).hexdigest()==r['combined_sha']
PY
then exit 0;fi
python studies/3485/producer.py "$base" > "$d/reproduced3485.json"
cmp "$d/reproduced3485.json" studies/3485/out/result.json
