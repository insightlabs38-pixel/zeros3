#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
verify(){ python - "$base" <<'PY'
import pathlib,hashlib,json,sys
base=pathlib.Path(sys.argv[1])
for n in ['3217','3227']:
 p=base/('zs-ipc-file'+n)
 for x in json.load(open('studies/'+n+'/out/result.json')):
  f=p/x['file'];assert f.is_file() and hashlib.sha256(f.read_bytes()).hexdigest()==x['sha']
  f=p/(x['file']+'.arrows');assert f.is_file() and hashlib.sha256(f.read_bytes()).hexdigest()==x['stream_sha']
for x in json.load(open('studies/3222/out/result.json'))['cases']:
 f=base/'zs-ipc-schema3222'/x['file'];assert f.is_file() and hashlib.sha256(f.read_bytes()).hexdigest()==x['sha']
for x in json.load(open('studies/3226/out/result.json'))['controls']:
 f=base/'zs-ipc-filecontrols3226'/x['file'];assert f.is_file() and hashlib.sha256(f.read_bytes()).hexdigest()==x['sha']
print('Exact Arrow IPC file and schema controls verified')
PY
}
if verify;then exit 0;fi
# Public source must use exact pinned airport data; helper restores all
# original controlled stream sources only if needed.
bash recovery-support/restore-ipc3210.sh
src="$base/zs-alp-actual3175/airports.csv"
for n in 3217 3227;do
 root="$base/zs-ipc-file$n";mkdir -p "$root";python "studies/$n/file-to-stream.py" "$src" "$root" > "$root/restore-manifest.json";cmp "$root/restore-manifest.json" "studies/$n/out/result.json"
done
root="$base/zs-ipc-schema3222";mkdir -p "$root";python studies/3222/producer.py "$root" > "$root/restore-manifest.json";cmp "$root/restore-manifest.json" studies/3222/out/result.json
root="$base/zs-ipc-filecontrols3226";mkdir -p "$root";python studies/3226/controls.py "$base/zs-ipc-schema3222" "$root" > "$root/restore-manifest.json";cmp "$root/restore-manifest.json" studies/3226/out/result.json
verify
