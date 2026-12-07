"""DF51 frozen holdout h51 (local authentic inputs no DF cohort used, plus labeled synthetic controls).
usage: python3 -I mkhold51.py OUT GOROOT
H51-runtime: files directly in GOROOT/src/runtime (Go and assembly sources; no subdirectories)
H51-py:      *.py under /usr/lib/python3.13 (not test/, idlelib/, site-packages/), at most 256 KiB, first 1500 by path
H51-perl:    every file under /usr/share/perl5 (small package tree)
H51-locale:  every file under /usr/share/i18n/locales (text locale definitions)
H51-bin:     /usr/bin/{ctest,cpack,python3.11,openssl,x86_64-linux-gnu-ld.bfd} (authentic ELF executables)
H51-ndjson:  160 synthetic JSON-lines logs, seed 5151 (synthetic, labeled)
H51-rnd:     24 random 160 KiB objects, seed 5151 (synthetic, incompressible control)"""
import hashlib, json, random, sys
from pathlib import Path
OUT, GOROOT = Path(sys.argv[1]), Path(sys.argv[2])
rows = []
def put(fam, name, data):
    d = OUT / fam / name; d.parent.mkdir(parents=True, exist_ok=True); d.write_bytes(data)
    rows.append((fam, "h51", "C", name, len(data), hashlib.sha256(data).hexdigest()))
for p in sorted((GOROOT / "src/runtime").iterdir()):
    if p.is_file(): put("H51-runtime", "runtime/" + p.name, p.read_bytes())
py = Path("/usr/lib/python3.13")
sel = [p for p in sorted(py.rglob("*.py")) if p.is_file() and p.stat().st_size <= 256 << 10
       and not {"test", "idlelib", "site-packages"} & set(p.relative_to(py).parts)]
for p in sel[:1500]:
    put("H51-py", "py/" + str(p.relative_to(py)), p.read_bytes())
for root, fam in ((Path("/usr/share/perl5"), "H51-perl"), (Path("/usr/share/i18n/locales"), "H51-locale")):
    for p in sorted(root.rglob("*")):
        if p.is_file() and not p.is_symlink(): put(fam, root.name + "/" + str(p.relative_to(root)), p.read_bytes())
for b in ("ctest", "cpack", "python3.11", "openssl", "x86_64-linux-gnu-ld.bfd"):
    put("H51-bin", "bin/" + b, (Path("/usr/bin") / b).read_bytes())
r = random.Random(5151)
for i in range(160):
    L = [json.dumps({"time": 1750000000 + i * 3600 + j, "level": r.choice(["INFO", "WARN", "ERROR", "DEBUG"]),
                     "host": f"node-{r.randint(1, 40):02d}", "route": r.choice(["/api/v1/items", "/api/v1/users", "/healthz", "/login", "/search"]),
                     "status": r.choice([200, 200, 200, 201, 304, 404, 500]), "bytes": r.randint(80, 90000),
                     "trace": "%016x" % r.getrandbits(64), "ms": round(r.expovariate(1 / 40), 3)}) for j in range(r.randint(150, 700))]
    put("H51-ndjson", f"logs/{i:03d}.jsonl", ("\n".join(L) + "\n").encode())
for i in range(24):
    put("H51-rnd", f"rnd/{i:02d}.bin", r.randbytes(160 << 10))
with open(OUT / "manifest-h51.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for x in rows: f.write("\t".join(map(str, x)) + "\n")
fam = {}
for x in rows: fam.setdefault(x[0], [0, 0]); fam[x[0]][0] += 1; fam[x[0]][1] += x[4]
for k, (n, b) in fam.items(): print(f"{k}\t{n} objects\t{b} B")
