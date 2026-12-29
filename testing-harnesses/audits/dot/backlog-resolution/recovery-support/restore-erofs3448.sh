#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
d="$base/zs-erofs3448";mkdir -p "$d/root"
p="$d/erofs-utils_1.8.6-1_amd64.deb"
if ! test -f "$p" || ! echo "81042b8c0c3eb63699aa7d0763dceedc675a747d9f5cfebf914b4160233f411e  $p"|sha256sum -c --status;then curl -fL --retry 2 https://deb.debian.org/debian/pool/main/e/erofs-utils/erofs-utils_1.8.6-1_amd64.deb -o "$p";fi
echo "81042b8c0c3eb63699aa7d0763dceedc675a747d9f5cfebf914b4160233f411e  $p"|sha256sum -c
dpkg-deb -x "$p" "$d/root"
bash recovery-support/restore-vhd3361.sh
if python - "$d" <<'PY'
import json,hashlib,pathlib,sys
d=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3448/out/result.json'))['producers']:
 p=d/r['file'];assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
PY
then exit 0;fi
python studies/3448/producer.py "$base" > "$d/reproduced.json"
cmp "$d/reproduced.json" studies/3448/out/result.json
