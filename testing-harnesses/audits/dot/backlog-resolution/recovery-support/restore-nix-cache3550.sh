#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;d="$base/zs-nar3543"
bash recovery-support/restore-nar3543.sh
if python - "$d" <<'PY'
import pathlib,json,hashlib,sys
d=pathlib.Path(sys.argv[1]);r=json.load(open('studies/3550/out/result.json'))
for q in r['rows']:
 for o in q['objects']:
  p=d/('binary-'+q['codec']+'-a')/o['fields']['URL'];assert p.is_file()and hashlib.file_digest(p.open('rb'),'sha256').hexdigest()==o['wire_sha']
p=d/'dependent-cache.nar';assert p.is_file() and hashlib.file_digest(p.open('rb'),'sha256').hexdigest()==next(o['nar_sha']for o in r['rows'][0]['objects']if o['store']==r['dependent'])
assert pathlib.Path(r['dependent']).is_file()
PY
then exit 0;fi
python studies/3550/producer.py "$base" >"$d/reproduced3550.json";cmp studies/3550/out/result.json "$d/reproduced3550.json"
