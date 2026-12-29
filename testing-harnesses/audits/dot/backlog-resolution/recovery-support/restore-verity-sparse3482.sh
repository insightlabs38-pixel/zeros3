#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-verity3476.sh
d="$base/zs-verity3476"
if ! python - "$d" <<'PY'
import pathlib,sys,json,hashlib
d=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3479/out/result.json'))['rows']:
 p=d/r['hash_file'];assert p.is_file()and hashlib.sha256(p.read_bytes()).hexdigest()==r['hash_sha']
PY
then python studies/3479/producer.py "$base" > "$d/reproduced3479.json";cmp "$d/reproduced3479.json" studies/3479/out/result.json;fi
if ! test -f "$d/unaligned3482.bin" || ! echo "cb770a6ffc80634f17bbf272d8c424ba4c4e01c9c28a39f06a18d0ef2de8880c  $d/unaligned3482.bin"|sha256sum -c --status;then python studies/3482/producer.py "$base" > "$d/reproduced3482.json";cmp "$d/reproduced3482.json" studies/3482/out/result.json;fi
