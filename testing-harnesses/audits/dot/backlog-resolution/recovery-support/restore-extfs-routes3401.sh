#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-extfs3390.sh
if ! python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1]);a=json.load(open('studies/3396/out/result.json'));p=d/'zs-ext-collision3396/collision.img';assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==a['wire_sha']
PY
then
 if test -d "$base/zs-ext-collision3396/source";then mv "$base/zs-ext-collision3396/source" "$base/zs-ext-collision3396/source.previous.$(date +%s)";fi
 python studies/3396/collision.py "$base" > "$base/zs-ext-collision3396/reproduced.json";cmp "$base/zs-ext-collision3396/reproduced.json" studies/3396/out/result.json
fi
if ! python - "$base" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1]);a=json.load(open('studies/3400/out/result.json'))['receipt'];p=d/'zs-ext-htree3400/large-index.img';assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==a['wire_sha']
PY
then
 if test -d "$base/zs-ext-htree3400/source";then mv "$base/zs-ext-htree3400/source" "$base/zs-ext-htree3400/source.previous.$(date +%s)";fi
 python studies/3400/producer.py "$base" > "$base/zs-ext-htree3400/reproduced.json";cmp "$base/zs-ext-htree3400/reproduced.json" studies/3400/out/result.json
fi
