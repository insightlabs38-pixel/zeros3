#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
d="$base/zs-fat3429"
mkdir -p "$d/root"
get(){ local name="$1" sha="$2" url="$3"; if ! test -f "$d/$name" || ! echo "$sha  $d/$name" | sha256sum -c --status; then curl -fL --retry 2 "$url" -o "$d/$name"; fi; echo "$sha  $d/$name" | sha256sum -c; }
get fat12.raw 60aacdf576dad24743d80a66a045bcdfbbd0ef4d368cece060bf087ee114da2f https://raw.githubusercontent.com/log2timeline/dfvfs/9c59dd23901e7ba3e5e45be5f66cc34add6e5b95/test_data/fat12.raw
get dosfstools_4.2-1.2_amd64.deb 628551496a02e80eee83054b9c696b06ba8177159bf0afe9a5b4ab2fb94b1b41 https://deb.debian.org/debian/pool/main/d/dosfstools/dosfstools_4.2-1.2_amd64.deb
get mtools_4.0.48-1_amd64.deb e7069109ce49f5a450caeca681e454f24dc412f9fdb289cde54e115162203760 https://deb.debian.org/debian/pool/main/m/mtools/mtools_4.0.48-1_amd64.deb
for f in "$d"/dosfstools*.deb "$d"/mtools*.deb;do dpkg-deb -x "$f" "$d/root";done
bash recovery-support/restore-vhd3361.sh
if python - "$base" <<'PY'
import json,hashlib,sys,pathlib
d=pathlib.Path(sys.argv[1])/'zs-fat3433'
for r in json.load(open('studies/3433/out/result.json'))['receipts']:
 p=d/r['file'];assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha']
assert (d/'source/fragmented.bin').is_file()
PY
then exit 0;fi
if test -d "$base/zs-fat3433";then mv "$base/zs-fat3433" "$base/zs-fat3433-recovery-$(date +%s)";fi
mkdir -p "$base/zs-fat3433"
export LD_LIBRARY_PATH="$d/root/usr/lib/x86_64-linux-gnu:$d/root/lib/x86_64-linux-gnu"
python studies/3433/normalize.py "$base" > "$base/zs-fat3433/reproduced.json"
cmp "$base/zs-fat3433/reproduced.json" studies/3433/out/result.json
