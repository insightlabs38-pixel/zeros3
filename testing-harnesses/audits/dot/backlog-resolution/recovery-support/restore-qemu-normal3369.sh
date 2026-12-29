#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-qemu3364.sh
bash recovery-support/restore-vhd3361.sh
mkdir -p "$base/zs-qemu-images3364" "$base/zs-qemu-normal3368"
python - "$base" <<'PY'
import pathlib,hashlib,json,sys
p=pathlib.Path(sys.argv[1]);m=json.load(open('studies/3364/out/result.json'));raw=p/'zs-qemu-images3364/guest.raw'
def fh(f):
 h=hashlib.sha256()
 with f.open('rb')as r:
  for b in iter(lambda:r.read(1<<20),b''):h.update(b)
 return h.hexdigest()
if not raw.is_file() or fh(raw)!=m['source_sha']:
 a=(p/'zs-vhd3360/ext2.raw').read_bytes();b=(p/'zs-dot.xdz0Ui/toolchain/go/bin/go').read_bytes()
 assert hashlib.sha256(a).hexdigest()==m['source_raw_sha'] and hashlib.sha256(b).hexdigest()==m['go_sha']
 with raw.open('wb')as f:
  f.truncate(m['source_size']);f.seek(0);f.write(a);f.seek(16<<20);f.write(b);f.seek(52<<20);f.write(a)
 assert fh(raw)==m['source_sha']
PY
if python - "$base" <<'PY'
import pathlib,json,hashlib,sys
p=pathlib.Path(sys.argv[1])/'zs-qemu-normal3368';m=json.load(open('studies/3369/out/result.json'))
for r in m['receipts']:
 f=p/r['file'];assert f.is_file() and hashlib.sha256(f.read_bytes()).hexdigest()==r['sha']
PY
then exit 0;fi
python studies/3369/normalize.py "$base" > "$base/zs-qemu-normal3368/reproduced.json"
python - "$base" <<'PY'
import pathlib,json,sys
p=pathlib.Path(sys.argv[1]);x=json.load(open(p/'zs-qemu-normal3368/reproduced.json'));y=json.load(open('studies/3369/out/result.json'))
for a,b in zip(x['receipts'],y['receipts']):
 a.pop('allocated');b.pop('allocated')
assert x==y
PY
