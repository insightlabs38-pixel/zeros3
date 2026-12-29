#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-exfat3440.sh
d="$base/zs-exfat3435";p="$d/large3445.img"
if ! test -f "$p" || test "$(stat -c %s "$p")" != 8589934592;then
 PYTHONPATH="$d/fattools" python studies/3445/produce.py "$base" > "$d/reproduced3445.json"
fi
PYTHONPATH="$d/pylib" python studies/3446/inspect_large.py "$p" > "$d/reproduced3446.json"
python - "$d" <<'PY'
import pathlib,sys,json
p=pathlib.Path(sys.argv[1]);a=json.load(open(p/'reproduced3446.json'));b=json.load(open('studies/3446/out/result.json'))
a.pop('allocated_host');b.pop('allocated_host');assert a==b
PY
