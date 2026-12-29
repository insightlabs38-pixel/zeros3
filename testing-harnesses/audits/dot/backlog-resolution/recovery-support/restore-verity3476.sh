#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-erofs-split3453.sh
bash recovery-support/restore-erofs-sparse3472.sh
d="$base/zs-verity3476";mkdir -p "$d/root"
python - "$d" <<'PY'
import pathlib,sys,json,hashlib,urllib.request,subprocess
d=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3476/packages.json')):
 p=d/pathlib.Path(r['Filename']).name
 if not p.exists() or hashlib.sha256(p.read_bytes()).hexdigest()!=r['SHA256']:urllib.request.urlretrieve('https://deb.debian.org/debian/'+r['Filename'],p)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==r['SHA256'];subprocess.run(['dpkg-deb','-x',str(p),str(d/'root')],check=True)
PY
if python - "$d" <<'PY'
import pathlib,sys,json,hashlib
d=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3476/out/result.json'))['rows']:
 p=d/r['hash_file'];assert p.is_file()and hashlib.sha256(p.read_bytes()).hexdigest()==r['hash_sha']
assert (d/'one-block.bin').is_file()
PY
then exit 0;fi
python studies/3476/producer.py "$base" > "$d/reproduced3476.json"
cmp "$d/reproduced3476.json" studies/3476/out/result.json
