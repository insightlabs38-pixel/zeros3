#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-tiledb-largegeneric3079"
if ! test -d "$root";then PYTHONPATH="$base/zs-tiledb2918" python studies/3079/large-generic-producer.py "$root" "$base/zs-tiledb-history2918/sparse" >"$base/zs-tiledb-largegeneric3079-receipt.json";fi
python - "$root" <<'PY'
import pathlib,json,sys,hashlib
r=json.load(open('studies/3079/out/result.json'));root=pathlib.Path(sys.argv[1]);p=list((root/'__meta').glob('__10000_10000_*'));assert len(p)==1;b=p[0].read_bytes();assert len(b)==r['wire'] and hashlib.sha256(b).hexdigest()==r['wire_sha'];print('preserved exact large generic producer bytes')
PY
