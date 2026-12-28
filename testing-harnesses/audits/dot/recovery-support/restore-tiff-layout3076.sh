#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
bash recovery-support/restore-cog3062.sh
base=/workspace/scratch/59970b1bf780;root="$base/zs-tiff-layout3076"
if ! test -d "$root";then python studies/3076/tiff-layout-holdout.py "$root" "$base/zs-cog3062" >"$base/zs-tiff-layout3076-receipt.json";cmp studies/3076/out/result.json "$base/zs-tiff-layout3076-receipt.json";fi
python - "$root" <<'PY'
import pathlib,json,hashlib,sys
root=pathlib.Path(sys.argv[1]);rows=json.load(open('studies/3076/out/result.json'))
for x in rows:
 b=(root/x['file']).read_bytes();assert len(b)==x['wire_bytes'] and hashlib.sha256(b).hexdigest()==x['wire_sha']
print('preserved exact typed layout TIFF sources')
PY
