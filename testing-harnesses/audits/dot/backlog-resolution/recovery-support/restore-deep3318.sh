#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;dest="$base/zs-pq-deep3318"
verify(){ python - "$dest" <<'PY'
import pathlib,json,hashlib,sys
p=pathlib.Path(sys.argv[1]);x=json.load(open('studies/3318/out/result.json'));q=p/x['file'];assert q.is_file() and hashlib.sha256(q.read_bytes()).hexdigest()==x['sha']
PY
}
if verify;then exit 0;fi
bash recovery-support/restore-airport-20261228T2243.sh
python studies/3318/producer.py "$base/zs-alp-actual3175/airports.csv" "$dest" > "$dest/restore-manifest.json";cmp "$dest/restore-manifest.json" studies/3318/out/result.json;verify
