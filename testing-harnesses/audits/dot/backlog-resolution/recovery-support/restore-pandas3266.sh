#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-pq-pandas3266"
verify(){ python - "$root" <<'PY'
import pathlib,hashlib,json,sys
p=pathlib.Path(sys.argv[1])
for f in json.load(open('studies/3266/out/result.json'))['sources']:
 q=p/f['file'];assert q.is_file() and hashlib.sha256(q.read_bytes()).hexdigest()==f['sha']
PY
}
if verify;then exit 0;fi
bash recovery-support/restore-ipc3210.sh
mkdir -p "$root";python studies/3266/producer.py "$root" "$base/zs-alp-actual3175/airports.csv" > "$root/restore-manifest.json";cmp "$root/restore-manifest.json" studies/3266/out/result.json
verify
