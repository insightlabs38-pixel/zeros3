#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
verify(){ python - "$base" <<'PY'
import pathlib,json,hashlib,sys
p=pathlib.Path(sys.argv[1])
for n,dir in [('3236','zs-ipc-schema-mix3236'),('3237','zs-ipc-union3237')]:
 for x in json.load(open('studies/'+n+'/out/result.json'))['sources']:
  b=p/dir/x['name'];assert b.is_file() and hashlib.sha256(b.read_bytes()).hexdigest()==x['sha'],x['name']
print('Exact mixed Arrow IPC schema/frame sources verified')
PY
}
if verify;then exit 0;fi
bash recovery-support/restore-ipc3210.sh
for n in 3236 3237;do
 if test "$n" = 3236;then root="$base/zs-ipc-schema-mix3236";mkdir -p "$root";python studies/3236/mix.py "$base/zs-ipc3210" "$root" > "$root/restore-manifest.json";else root="$base/zs-ipc-union3237";mkdir -p "$root";python studies/3237/union-mix.py "$root" > "$root/restore-manifest.json";fi
 cmp "$root/restore-manifest.json" "studies/$n/out/result.json"
done
verify
