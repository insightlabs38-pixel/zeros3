#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-extfs3384.sh
if python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])/'zs-ext-xattr3403';r=json.load(open('studies/3403/out/result.json'));p=d/'xattrs.img';assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
then exit 0;fi
python studies/3403/xattrs.py "$base" > "$base/zs-ext-xattr3403/reproduced.json"
cmp "$base/zs-ext-xattr3403/reproduced.json" studies/3403/out/result.json
