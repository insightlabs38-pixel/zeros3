#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
verify(){ python - "$base" <<'PY'
import pathlib,hashlib,json,sys
base=pathlib.Path(sys.argv[1])
for n in ['3243','3244']:
 for x in json.load(open('studies/'+n+'/out/result.json')):
  p=base/('zs-pq-index'+n)/x['file'];assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==(x.get('wire_sha')or x['sha']),x['file']
print('Exact indexed Parquet projection sources verified')
PY
}
if verify;then exit 0;fi
bash recovery-support/restore-cog3062.sh
bash recovery-support/restore-geoparquet3118.sh
bash recovery-support/restore-ipc3210.sh
root="$base/zs-pq-index3243";mkdir -p "$root"
python studies/3243/producer.py "$base/zs-geoparquet3118/native-clustered.parquet" "$root" > "$root/restore-manifest.json";cmp "$root/restore-manifest.json" studies/3243/out/result.json
root="$base/zs-pq-index3244";mkdir -p "$root"
python studies/3244/producer.py "$base/zs-alp-actual3175/airports.csv" "$root" > "$root/restore-manifest.json";cmp "$root/restore-manifest.json" studies/3244/out/result.json
verify
