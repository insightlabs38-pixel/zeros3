"""DF52 frozen holdout h52 (local authentic inputs no DF cohort used, plus labeled synthetic controls).
usage: python3 -I mkhold52.py OUT GOROOT
H52-inc:  every regular file under /usr/include (C/C++ headers)
H52-tz:   every regular file under /usr/share/zoneinfo (small binary TZif)
H52-mime: every regular file under /usr/share/mime (small XML)
H52-go:   every regular file under GOROOT/src/go (Go sources and testdata)
H52-bin:  the 4 largest regular files directly in /usr/bin not used by H51 (large ELF control)
H52-json: 20000 synthetic small JSON documents, seed 5252 (synthetic, labeled)
H52-rnd:  5000 random 1 KiB objects, seed 5252 (synthetic, incompressible control)"""
import hashlib, json, random, sys
from pathlib import Path
OUT, GOROOT = Path(sys.argv[1]), Path(sys.argv[2])
rows = []
def put(fam, name, data):
    d = OUT / fam / name; d.parent.mkdir(parents=True, exist_ok=True); d.write_bytes(data)
    rows.append((fam, "h52", "C", name, len(data), hashlib.sha256(data).hexdigest()))
for root, fam in ((Path("/usr/include"), "H52-inc"), (Path("/usr/share/zoneinfo"), "H52-tz"),
                  (Path("/usr/share/mime"), "H52-mime"), (GOROOT / "src/go", "H52-go")):
    for p in sorted(root.rglob("*")):
        if p.is_file() and not p.is_symlink(): put(fam, root.name + "/" + str(p.relative_to(root)), p.read_bytes())
used = {"ctest", "cpack", "python3.11", "openssl", "x86_64-linux-gnu-ld.bfd"}
bins = sorted((p for p in Path("/usr/bin").iterdir() if p.is_file() and not p.is_symlink() and p.name not in used),
              key=lambda p: (-p.stat().st_size, p.name))[:4]
for p in bins: put("H52-bin", "bin/" + p.name, p.read_bytes())
r = random.Random(5252)
words = ["alpha", "beta", "gamma", "delta", "user", "order", "item", "status", "active", "pending", "region", "eu", "us"]
for i in range(20000):
    doc = {"id": i, "kind": r.choice(words), "owner": "u%05d" % r.randint(1, 4000), "created": 1760000000 + r.randint(0, 9999999),
           "tags": r.sample(words, r.randint(1, 4)), "score": round(r.random() * 100, 3), "note": " ".join(r.choice(words) for _ in range(r.randint(5, 60)))}
    put("H52-json", "json/%05d/%05d.json" % (i // 1000, i), json.dumps(doc).encode())
for i in range(5000):
    put("H52-rnd", "rnd/%04d.bin" % i, r.randbytes(1024))
with open(OUT / "manifest-h52.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for x in rows: f.write("\t".join(map(str, x)) + "\n")
