"""DF47 development additions (local inputs only; not holdouts).
usage: python3 -I mkdev47.py OUT GOROOT   (OUT already holds DF46's mkdev.py panel)"""
import hashlib, random, sys
from pathlib import Path
OUT, GOROOT = Path(sys.argv[1]), Path(sys.argv[2])
rows = []
def put(fam, name, data):
    d = OUT / fam / name; d.parent.mkdir(parents=True, exist_ok=True); d.write_bytes(data)
    rows.append((fam, "dev", "C", name, len(data), hashlib.sha256(data).hexdigest()))
for p in sorted((GOROOT / "pkg/tool/linux_amd64").iterdir()):
    put("D47-tool", "tool/" + p.name, p.read_bytes())
r = random.Random(47)
for i in range(64):
    put("D47-rnd64", f"rnd/{i:02d}.bin", r.randbytes(256 << 10))
with open(OUT / "manifest-dev47.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for x in rows: f.write("\t".join(map(str, x)) + "\n")
print(len(rows), "objects")
