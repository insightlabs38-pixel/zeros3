"""DF47 frozen holdout h47 (local authentic inputs never used by any DF cohort, plus labeled synthetic controls).
usage: python3 -I mkhold47.py OUT GOROOT
H47-crypto: every file under GOROOT/src/crypto (Go sources, testdata, text and binary)
H47-small:  files of at most 4 KiB under GOROOT/src/*/testdata and GOROOT/src/*/*/testdata, first 6000 by path
H47-bin:    ten ELF binaries from /usr/bin (authentic executables)
H47-rnd:    48 random 192 KiB objects (seed 4747; synthetic, incompressible control)
(synth:8000:640:4711 is the generated small-object control, built by the harness)"""
import hashlib, random, sys
from pathlib import Path
OUT, GOROOT = Path(sys.argv[1]), Path(sys.argv[2])
rows = []
def put(fam, name, data):
    d = OUT / fam / name; d.parent.mkdir(parents=True, exist_ok=True); d.write_bytes(data)
    rows.append((fam, "h47", "C", name, len(data), hashlib.sha256(data).hexdigest()))
for p in sorted((GOROOT / "src/crypto").rglob("*")):
    if p.is_file(): put("H47-crypto", "crypto/" + str(p.relative_to(GOROOT / "src/crypto")), p.read_bytes())
small = sorted(p for pat in ("src/*/testdata/**/*", "src/*/*/testdata/**/*") for p in GOROOT.glob(pat)
               if p.is_file() and p.stat().st_size <= 4096 and "crypto" not in p.parts)
for p in small[:6000]:
    put("H47-small", "td/" + str(p.relative_to(GOROOT / "src")), p.read_bytes())
for b in ("rg", "git", "strace", "tmux", "nasm", "gpg", "bash", "age", "ndisasm", "redis-check-aof"):
    put("H47-bin", "bin/" + b, (Path("/usr/bin") / b).read_bytes())
r = random.Random(4747)
for i in range(48):
    put("H47-rnd", f"rnd/{i:02d}.bin", r.randbytes(192 << 10))
with open(OUT / "manifest-h47.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for x in rows: f.write("\t".join(map(str, x)) + "\n")
fam = {}
for x in rows: fam.setdefault(x[0], [0, 0]); fam[x[0]][0] += 1; fam[x[0]][1] += x[4]
for k, (n, b) in fam.items(): print(f"{k}\t{n} objects\t{b} B")
