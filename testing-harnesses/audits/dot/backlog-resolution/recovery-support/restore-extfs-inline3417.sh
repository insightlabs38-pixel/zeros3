#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-e2fs3383.sh
for n in 3416 3417;do
 if python - "$base" "$n" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])/('zs-ext-inline'+sys.argv[2]);m=json.load(open('studies/'+sys.argv[2]+'/out/result.json'));p=d/'inline.img';assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==m['wire_sha']
PY
 then continue;fi
 if test -d "$base/zs-ext-inline$n/source";then mv "$base/zs-ext-inline$n/source" "$base/zs-ext-inline$n/source.previous.$(date +%s)";fi
 python studies/$n/producer.py "$base" > "$base/zs-ext-inline$n/reproduced.json";cmp "$base/zs-ext-inline$n/reproduced.json" studies/$n/out/result.json
done
