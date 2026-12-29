#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-e2fs3383.sh
if python - "$base" <<'PY'
import json,hashlib,sys,pathlib
d=pathlib.Path(sys.argv[1])/'zs-extfs3390';m=json.load(open('studies/3390/out/result.json'))['receipt'];p=d/'extent-htree.img'
assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==m['wire_sha']
PY
then exit 0;fi
# only a missing/unmatched generated scratch source tree is replaced
if test -d "$base/zs-extfs3390/source";then mv "$base/zs-extfs3390/source" "$base/zs-extfs3390/source.previous.$(date +%s)";fi
python studies/3390/producer.py "$base" > "$base/zs-extfs3390/reproduced.json"
cmp "$base/zs-extfs3390/reproduced.json" studies/3390/out/result.json
