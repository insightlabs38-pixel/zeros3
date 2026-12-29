#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;d="$base/zs-squashfs3511";mkdir -p "$d/root"
bash recovery-support/restore-erofs-sparse3472.sh
f="$base/zs-erofs3448";if ! test -f "$f/hybrid3495-holdout/large-sparse.bin";then
 mkdir -p "$f/hybrid3495-holdout";cp -a "$f/source/." "$f/hybrid3495-holdout/";cp --sparse=always "$f/sparse3472/source/sparse.bin" "$f/hybrid3495-holdout/large-sparse.bin";cp --reflink=auto "$f/source/repeat.bin" "$f/hybrid3495-holdout/repeat-copy.bin";touch -d @1610000000 "$f/hybrid3495-holdout/" "$f/hybrid3495-holdout/large-sparse.bin" "$f/hybrid3495-holdout/repeat-copy.bin"
fi
python - "$d" <<'PY'
import pathlib,sys,json,hashlib,urllib.request,subprocess
d=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3511/packages.json')):
 p=d/pathlib.Path(r['Filename']).name
 if not p.exists()or hashlib.sha256(p.read_bytes()).hexdigest()!=r['SHA256']:urllib.request.urlretrieve('https://deb.debian.org/debian/'+r['Filename'],p)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==r['SHA256'];subprocess.run(['dpkg-deb','-x',str(p),str(d/'root')],check=True)
PY
if python - "$d" <<'PY'
import pathlib,json,hashlib,sys
d=pathlib.Path(sys.argv[1])
for x in json.load(open('studies/3511/out/result.json'))['rows']:
 p=d/(x['name']+'-a.sqfs');assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha']
PY
then exit 0;fi
python studies/3511/producer.py "$base" > "$d/reproduced3511.json";cmp "$d/reproduced3511.json" studies/3511/out/result.json
