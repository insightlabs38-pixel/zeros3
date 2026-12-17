"""DF47 frozen holdout h47b (after the h47 revision; disjoint from h47, dev and every DF cohort).
usage: python3 -I mkhold47b.py OUT GOROOT
H47b-compile: every file under GOROOT/src/cmd/compile (Go sources and testdata)
H47b-small:   files of at most 4 KiB under testdata dirs at depth >= 3 below GOROOT/src/cmd (not cmd/compile),
              first 4000 by path (h47 used only src/*/testdata and src/*/*/testdata)
H47b-bin:     ten other ELF binaries from /usr/bin
H47b-rnd:     48 random 192 KiB objects (seed 4848; synthetic, incompressible control)
(synth:8000:640:4848 is the generated small-object control)"""
import hashlib, random, sys
from pathlib import Path
OUT, GOROOT = Path(sys.argv[1]), Path(sys.argv[2])
rows = []
def put(fam, name, data):
    d = OUT / fam / name; d.parent.mkdir(parents=True, exist_ok=True); d.write_bytes(data)
    rows.append((fam, "h47b", "C", name, len(data), hashlib.sha256(data).hexdigest()))
cmd = GOROOT / "src/cmd"
for p in sorted((cmd / "compile").rglob("*")):
    if p.is_file(): put("H47b-compile", "compile/" + str(p.relative_to(cmd / "compile")), p.read_bytes())
small = []
for p in sorted(cmd.rglob("*")):
    rel = p.relative_to(cmd).parts
    if not p.is_file() or rel[0] == "compile" or p.stat().st_size > 4096: continue
    if "testdata" in rel and rel.index("testdata") >= 2: small.append(p)
for p in small[:4000]:
    put("H47b-small", "cmd/" + str(p.relative_to(cmd)), p.read_bytes())
for b in ("Xvfb", "gdb", "perl", "php8.3", "python3.12", "redis-check-rdb", "systemctl", "vim.basic",
          "x86_64-linux-gnu-ld.gold", "x86_64-linux-gnu-dwp"):
    put("H47b-bin", "bin/" + b, (Path("/usr/bin") / b).read_bytes())
r = random.Random(4848)
for i in range(48):
    put("H47b-rnd", f"rnd/{i:02d}.bin", r.randbytes(192 << 10))
with open(OUT / "manifest-h47b.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for x in rows: f.write("\t".join(map(str, x)) + "\n")
fam = {}
for x in rows: fam.setdefault(x[0], [0, 0]); fam[x[0]][0] += 1; fam[x[0]][1] += x[4]
for k, (n, b) in fam.items(): print(f"{k}\t{n} objects\t{b} B")
