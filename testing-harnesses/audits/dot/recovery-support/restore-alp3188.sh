#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
root="$base/zs-alp-holdout3188"
verify(){ python - "$root" <<'PY'
import pathlib,hashlib,json,sys
r=pathlib.Path(sys.argv[1]);x=json.load(open('studies/3188/out/result.json'))
for f in x['sources']:
 p=r/f['file'];assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==f['sha'],f['file']
print('Exact controlled ALP source holdout verified')
PY
}
if verify;then exit 0;fi
# If source fixtures are absent, retrieve the exact four public Git blobs
# from source.json study3175 via the authorized connector, decode and
# verify their SHA256. Never substitute a different source revision.
test -f "$base/zs-alp-actual3175/airports.csv"
test -f "$base/zs-alp-actual3175/seattle-weather.csv"
export PYTHONPATH="$base/zs-array2093-vendor"
python studies/3188/producer.py "$base/zs-alp-actual3175" "$root" > "$root/restore-manifest.json"
cmp "$root/restore-manifest.json" studies/3188/out/result.json
verify
