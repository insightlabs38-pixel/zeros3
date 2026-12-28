#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
verify(){ python - "$base" <<'PY'
import pathlib,hashlib,json,sys
base=pathlib.Path(sys.argv[1])
for n in ['3210','3211']:
 r=json.load(open('studies/'+n+'/out/result.json'));p=base/('zs-ipc'+n)
 for x in r['sources']:
  b=p/x['file'];assert b.is_file() and hashlib.sha256(b.read_bytes()).hexdigest()==x['sha'],x['file']
 if r.get('no_eos'):
  x=r['no_eos'];b=p/x['file'];assert b.is_file() and hashlib.sha256(b.read_bytes()).hexdigest()==x['sha']
 b=p/'merged.arrows';assert b.is_file() and hashlib.sha256(b.read_bytes()).hexdigest()==r['merged_sha']
for name,x in json.load(open('studies/3215/out/result.json')).items():
 b=base/'zs-ipc3215'/name;assert b.is_file() and hashlib.sha256(b.read_bytes()).hexdigest()==x['sha']
print('Exact Arrow IPC source and external merged fixtures verified')
PY
}
if verify;then exit 0;fi
# Public airport input must be independently fetched through authorized
# connector from study3175 exact source pin and SHA, not replaced.
src="$base/zs-alp-actual3175/airports.csv"
test -f "$src"
echo 'caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3  '"$src" | sha256sum -c -
for n in 3210 3211;do
 root="$base/zs-ipc$n";mkdir -p "$root";python "studies/$n/producer.py" "$src" "$root" > "$root/restore-manifest.json";cmp "$root/restore-manifest.json" "studies/$n/out/result.json"
done
root="$base/zs-ipc3215";mkdir -p "$root"
python studies/3215/controls.py "$base/zs-ipc3210" "$root" > "$root/restore-manifest.json";cmp "$root/restore-manifest.json" studies/3215/out/result.json
verify
