#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;d="$base/zs-fsverity3499";mkdir -p "$d/root"
bash recovery-support/restore-erofs-sparse3472.sh
if ! test -f "$base/zs-erofs3448/hybrid3495-original-a.img";then
 python studies/3495/writer.py "$base" "$base/zs-erofs3448/source" original > "$d/hybrid-replay.json"
 cmp studies/3495/out/original.json "$d/hybrid-replay.json"
fi
if ! test -f "$base/zs-training3490-a/91-5/state.safetensors";then
 python -m pip install --no-deps --target "$base/zs-train3490-deps" 'safetensors==0.7.0' --disable-pip-version-check
 PYTHONPATH="$base/zs-train3490-deps" OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1 python studies/3490/producer.py "$base/zs-training3490-a" > "$d/training-replay.json"
 cmp studies/3490/out/producer.json "$d/training-replay.json"
fi
python - "$d" <<'PY'
import pathlib,sys,json,hashlib,urllib.request,subprocess
d=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3499/packages.json')):
 p=d/pathlib.Path(r['Filename']).name
 if not p.exists()or hashlib.sha256(p.read_bytes()).hexdigest()!=r['SHA256']:urllib.request.urlretrieve('https://deb.debian.org/debian/'+r['Filename'],p)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==r['SHA256'];subprocess.run(['dpkg-deb','-x',str(p),str(d/'root')],check=True)
PY
if python - "$d" <<'PY'
import pathlib,json,hashlib,sys
d=pathlib.Path(sys.argv[1])
for x in json.load(open('studies/3499/out/result.json'))['rows']:
 for path,sha in [(pathlib.Path(x['source']),x['source_sha']),(d/x['tree'],x['tree_sha']),(d/x['descriptor'],x['descriptor_sha'])]:
  assert path.is_file()and hashlib.sha256(path.read_bytes()).hexdigest()==sha,path
PY
then exit 0;fi
python studies/3499/producer.py "$base" > "$d/reproduced3499.json";cmp studies/3499/out/result.json "$d/reproduced3499.json"
