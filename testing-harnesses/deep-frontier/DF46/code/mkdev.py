"""DF46 development panel (local inputs only; nothing here is a holdout).
usage: python3 -I mkdev.py OUT GOROOT ZBIN"""
import hashlib, os, random, shutil, sys
from pathlib import Path
OUT, GOROOT, ZBIN = Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3])
rows = []
def put(fam, kind, name, data):
    d = OUT / fam / name; d.parent.mkdir(parents=True, exist_ok=True); d.write_bytes(data)
    rows.append((fam, "dev", kind, name, len(data), hashlib.sha256(data).hexdigest()))
for p in sorted((GOROOT / "src/net").rglob("*.go")):
    put("D46-gnet", "C", "net/" + str(p.relative_to(GOROOT / "src/net")), p.read_bytes())
for p in sorted((GOROOT / "api").glob("*.txt")):
    put("D46-api", "C", "api/" + p.name, p.read_bytes())
for c in ("f59a37a", "1d9128d", "04e574d"):   # engine release history, oldest first (DF44, DF43, DF45 closes)
    pass
for c in ("1d9128d", "f59a37a", "04e574d"):
    put("D46-zbin", "V", f"zeros3@{c}", (ZBIN / f"zeros3-{c}").read_bytes())
    put("D46-zsrc", "V", f"zeros3.go@{c}", (ZBIN / f"z-{c}.go").read_bytes())
put("D46-rnd", "S", "random-6m.bin", random.Random(46).randbytes(6 << 20))
with open(OUT / "manifest-dev.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault(r[0], [0, 0]); fam[r[0]][0] += 1; fam[r[0]][1] += r[4]
for k, (n, b) in fam.items(): print(f"{k}\t{n} objects\t{b} B")
