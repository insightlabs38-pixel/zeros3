#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;root="$base/zs-pq-offsetspread3283"
verify(){ test -f "$root/spread.parquet" && test "$(sha256sum "$root/spread.parquet"|cut -d' ' -f1)" = 30172b78899ac3a7d16ab9c1abbf9f8d21197448f25ee3c02786e575d9f4c931; }
if verify;then exit 0;fi
bash recovery-support/restore-bloom3254.sh
mkdir -p "$root";python studies/3283/producer.py "$base" "$root" > "$root/restore-manifest.json"
# Filesystem sparse allocation is environment-dependent; compare all logical
# source/offset/output receipts except the physical allocated byte observation.
python - "$root" <<'PY'
import json,pathlib,sys
a=json.load(open('studies/3283/out/result.json'));b=json.load(open(pathlib.Path(sys.argv[1])/'restore-manifest.json'))
a.pop('allocated_bytes');b.pop('allocated_bytes');assert a==b
PY
verify
