#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;d="$base/zs-nar3543";mkdir -p "$d/root"
bash recovery-support/restore-erofs-sparse3472.sh
f="$base/zs-erofs3448";if ! test -f "$f/hybrid3495-holdout/large-sparse.bin";then
 mkdir -p "$f/hybrid3495-holdout";cp -a "$f/source/." "$f/hybrid3495-holdout/";cp --sparse=always "$f/sparse3472/source/sparse.bin" "$f/hybrid3495-holdout/large-sparse.bin";cp --reflink=auto "$f/source/repeat.bin" "$f/hybrid3495-holdout/repeat-copy.bin";touch -d @1610000000 "$f/hybrid3495-holdout/" "$f/hybrid3495-holdout/large-sparse.bin" "$f/hybrid3495-holdout/repeat-copy.bin"
fi
python - <<'PY'
import pathlib,subprocess,json,hashlib
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-nar3543')
for x in json.load(open('studies/3543/packages.json')):
 p=base/pathlib.Path(x['Filename']).name
 if not p.exists():subprocess.run(['curl','-fLsS','--max-time','60','https://deb.debian.org/debian/'+x['Filename'],'-o',str(p)],check=True)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==x['SHA256'];subprocess.run(['dpkg-deb','-x',str(p),str(base/'root')],check=True)
PY
if python - "$d" <<'PY'
import pathlib,json,hashlib,sys
d=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3543/out/result.json'))['rows']+json.load(open('studies/3545/out/result.json')):
 p=d/(r['name']+'.nar');assert p.is_file()and p.stat().st_size==r['wire']and hashlib.file_digest(p.open('rb'),'sha256').hexdigest()==r['wire_sha']
 assert pathlib.Path(r['source']).exists()or pathlib.Path(r['source']).is_symlink()
PY
then exit 0;fi
python studies/3543/producer.py "$base" >"$d/reproduced3543.json"
python - "$d/reproduced3543.json" <<'PY'
import json,sys
a=json.load(open('studies/3543/out/result.json'));b=json.load(open(sys.argv[1]))
for j in (a,b):
 for r in j['rows']:r.pop('allocated')
assert a==b
PY
python studies/3544/reference.py "$base" >"$d/reproduced3544.json";cmp studies/3544/out/result.json "$d/reproduced3544.json"
python studies/3545/producer.py "$base" >"$d/reproduced3545.json";cmp studies/3545/out/result.json "$d/reproduced3545.json"
