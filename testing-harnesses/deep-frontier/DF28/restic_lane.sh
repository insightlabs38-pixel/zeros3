#!/bin/bash
# DF28 backup control: restic (pinned 0.17.3, CDC + zstd auto, encrypted) over the same workload s3lane.py
# writes, every version a distinct file (equal retained history). Prints one JSON row.
# usage: restic_lane.sh RESTIC CORPUS WORK
set -euo pipefail
R=$1 corpus=$2 w=$3
rm -rf "$w"; mkdir -p "$w/tree" "$w/restore"
python3 -I - "$corpus" "$w/tree" <<'EOF'
import sys, random
from pathlib import Path
sys.argv[0] = ''
corpus, tree = Path(sys.argv[1]), Path(sys.argv[2])
rng = random.Random(28028)   # same seed and order as s3lane.py
def put(k, b):
    p = tree / k; p.parent.mkdir(parents=True, exist_ok=True); p.write_bytes(b)
fams = {}
for p in sorted(corpus.iterdir()):
    if p.name.startswith("wire-"):
        if p.name.startswith("wire-typescript"):
            put(f"tgz/{p.name}", p.read_bytes())
        continue
    fams.setdefault(p.name.rsplit("-", 1)[0], []).append(p)
for fam, ps in fams.items():
    for p in ps:
        put(f"hist/{fam}/{p.name}", p.read_bytes())
for i in range(16):
    put(f"rand/{i:02d}", rng.randbytes(1 << 20))
for i in range(256):
    put(f"small/{i:03d}", rng.randbytes(4096) if i % 2 else rng.randbytes(256) * 16)
EOF
export RESTIC_PASSWORD=df28 RESTIC_REPOSITORY="$w/repo"
$R init -q
logical=$(find "$w/tree" -type f -printf '%s\n' | awk '{s+=$1} END{print s}')
TIMEFORMAT='%R %U %S'
{ time $R backup -q "$w/tree" >/dev/null; } 2> "$w/time.b"
alloc=$(find "$w/repo" -type f -printf '%b\n' | awk '{s+=$1*512} END{print s}')
{ time $R restore -q latest --target "$w/restore" >/dev/null; } 2> "$w/time.r"
diff -r "$w/tree" "$w/restore$w/tree" >/dev/null && exact=true || exact=false
read br bu bs < "$w/time.b"; read rr ru rs < "$w/time.r"
printf '{"system":"restic-0.17.3","logical":%s,"alloc":%s,"backup_s":%s,"backup_cpu_s":%s,"restore_s":%s,"restore_cpu_s":%s,"exact":%s}\n' \
  "$logical" "$alloc" "$br" "$(echo "$bu+$bs" | bc)" "$rr" "$(echo "$ru+$rs" | bc)" "$exact"
