#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
bash recovery-support/restore-cog3062.sh
root=/workspace/scratch/59970b1bf780/zs-cog3062
if ! test -f "$root/sparse-deflate.tif";then python studies/3067/sparse-cog-producer.py "$root" >"$root/sparse-replay.json";cmp studies/3067/out/result.json "$root/sparse-replay.json";fi
python - "$root" <<'PY'
import pathlib,hashlib,json,sys
r=json.load(open('studies/3067/out/result.json'));p=pathlib.Path(sys.argv[1])/r['file'];b=p.read_bytes();assert len(b)==r['wire'] and hashlib.sha256(b).hexdigest()==r['sha'];print('preserved exact sparse TIFF source')
PY
