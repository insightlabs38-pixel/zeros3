#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
root=/workspace/scratch/59970b1bf780/zs-geo-semantic3201
verify(){ python - "$root" <<'PY'
import pathlib,hashlib,json,sys
p=pathlib.Path(sys.argv[1])
for x in json.load(open('studies/3201/out/result.json')):
 f=p/x['file'];assert f.is_file() and hashlib.sha256(f.read_bytes()).hexdigest()==x['wire_sha'],x['file']
print('Exact geometry semantic sources verified')
PY
}
if verify;then exit 0;fi
bash recovery-support/restore-cog3062.sh
bash recovery-support/restore-geoparquet3118.sh
mkdir -p "$root"
python studies/3201/producer.py /workspace/scratch/59970b1bf780/zs-geoparquet3118/native-clustered.parquet "$root" > "$root/restore-manifest.json"
cmp "$root/restore-manifest.json" studies/3201/out/result.json
verify
