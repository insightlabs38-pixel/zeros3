#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
root="$base/zs-pq-bloom3254"
verify(){ python - "$root" <<'PY'
import pathlib,hashlib,json,sys
p=pathlib.Path(sys.argv[1]);m=json.load(open('studies/3254/out/result.json'))
for f in m['files']:
 q=p/f['file'];assert q.is_file() and hashlib.sha256(q.read_bytes()).hexdigest()==f['sha']
assert hashlib.sha256((p/'queries.json').read_bytes()).hexdigest()==m['query_manifest_sha']
PY
}
if verify;then exit 0;fi
bash recovery-support/restore-ipc3210.sh
mkdir -p "$root"
python studies/3254/producer.py "$base/zs-alp-actual3175/airports.csv" "$root" > "$root/restore-manifest.json"
cmp "$root/restore-manifest.json" studies/3254/out/result.json
verify
