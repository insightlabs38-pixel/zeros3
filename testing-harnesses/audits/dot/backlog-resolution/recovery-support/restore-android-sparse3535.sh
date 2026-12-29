#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;d="$base/zs-android-sparse3535";mkdir -p "$d/root"
bash recovery-support/restore-erofs-sparse3472.sh
f="$base/zs-erofs3448";if ! test -f "$f/hybrid3495-holdout/large-sparse.bin";then
 mkdir -p "$f/hybrid3495-holdout";cp -a "$f/source/." "$f/hybrid3495-holdout/";cp --sparse=always "$f/sparse3472/source/sparse.bin" "$f/hybrid3495-holdout/large-sparse.bin";cp --reflink=auto "$f/source/repeat.bin" "$f/hybrid3495-holdout/repeat-copy.bin";touch -d @1610000000 "$f/hybrid3495-holdout/" "$f/hybrid3495-holdout/large-sparse.bin" "$f/hybrid3495-holdout/repeat-copy.bin"
fi
if ! test -f "$base/zs-erofs3448/hybrid3495-original-a.img";then python studies/3495/writer.py "$base" "$base/zs-erofs3448/source" original >"$d/erofs-replay.json";cmp studies/3495/out/original.json "$d/erofs-replay.json";fi
python - <<'PY'
import pathlib,subprocess,json,hashlib
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-android-sparse3535')
for x in json.load(open('studies/3535/packages.json')):
 p=base/pathlib.Path(x['Filename']).name
 if not p.exists():subprocess.run(['curl','-fLsS','--max-time','45','https://deb.debian.org/debian/'+x['Filename'],'-o',str(p)],check=True)
 assert hashlib.sha256(p.read_bytes()).hexdigest()==x['SHA256'];subprocess.run(['dpkg-deb','-x',str(p),str(base/'root')],check=True)
PY
python studies/3535/producer.py "$base" >"$d/reproduced3535.json" 2>"$d/reproduced3535.log"
python - "$d/reproduced3535.json" <<'PY2'
import json,sys
a=json.load(open('studies/3535/out/result.json'));b=json.load(open(sys.argv[1]))
for rows in (a,b):
 for r in rows:r.pop('source_allocated');r.pop('expanded_allocated')
assert a==b,'source or wire identity differs'
PY2
python studies/3536/reference.py "$base" >"$d/reproduced3536.json" 2>"$d/reproduced3536.log";cmp studies/3536/out/result.json "$d/reproduced3536.json"
