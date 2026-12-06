#!/usr/bin/env python3
"""DF45 inputs: npm release histories (sha512-checked against the registry), plus a seeded random control.
dev: chosen for development (screening, thresholds). holdout: packages no earlier DF, F-audit or Dot cohort
fetched (repo grep at 19:30Z), chosen and frozen (FROZEN.md) before this script fetched them.
V families: one file across consecutive releases (the largest .js under dist/ or the named member).
C families: a filtered subset of a package's files across releases (small objects).
Every object goes to OUT/<family>/<name> and OUT/manifest-<set>.tsv (family kind name version-index size sha256).
usage: python3 -I fetch_df45.py OUT dev|holdout"""
import base64, hashlib, io, json, random, subprocess, sys, tarfile
from pathlib import Path

OUT = Path(sys.argv[1]); OUT.mkdir(parents=True, exist_ok=True)
WHICH = sys.argv[2]
CACHE = OUT / "_wire"; CACHE.mkdir(exist_ok=True)

def curl(url):
    return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "900", url], stdout=subprocess.PIPE, check=True).stdout

def npm_tgz(pkg, ver):
    meta = json.loads(curl(f"https://registry.npmjs.org/{pkg.replace('/', '%2f')}/{ver}"))
    integ = meta["dist"]["integrity"]; assert integ.startswith("sha512-")
    p = CACHE / f"{pkg.replace('/', '_')}-{ver}.tgz"
    data = p.read_bytes() if p.exists() else curl(meta["dist"]["tarball"])
    assert base64.b64encode(hashlib.sha512(data).digest()).decode() == integ[7:], (pkg, ver)
    p.write_bytes(data); return data

def members(data):
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as t:
        return {m.name: t.extractfile(m).read() for m in t.getmembers() if m.isfile()}

rows = []
def put(family, kind, name, vi, data):
    dst = OUT / family / name; dst.parent.mkdir(parents=True, exist_ok=True); dst.write_bytes(data)
    rows.append((family, kind, name, vi, len(data), hashlib.sha256(data).hexdigest()))

def versioned(family, pkg, vers, member=None):
    for i, v in enumerate(vers):
        ms = members(npm_tgz(pkg, v))
        if member is None:  # the largest .js under dist/ of the first release (else the largest .js)
            js = [n for n in ms if n.endswith(".js")]
            member = max([n for n in js if "/dist/" in n] or js, key=lambda n: (len(ms[n]), n))
        put(family, "V", f"{Path(member).name}@{v}", i, ms[member])

def collection(family, pkg, vers, want):
    for i, v in enumerate(vers):
        for n, d in sorted(members(npm_tgz(pkg, v)).items()):
            if want(n):
                put(family, "C", f"{n.split('/', 1)[1]}@{v}", i, d)

if WHICH == "dev":
    versioned("D45-leaflet", "leaflet", ["1.9.1", "1.9.2", "1.9.3", "1.9.4"], "package/dist/leaflet-src.js")
    versioned("D45-konva", "konva", ["9.3.0", "9.3.1", "9.3.2", "9.3.3"], "package/konva.js")
    versioned("D45-three", "three", ["0.169.0", "0.170.0", "0.171.0", "0.172.0"], "package/build/three.module.js")
    versioned("D45-rdom", "react-dom", ["18.0.0", "18.1.0", "18.2.0", "18.3.1"], "package/cjs/react-dom.development.js")
    collection("D45-mdi", "@mdi/svg", ["7.3.67", "7.4.47"], lambda n: n.startswith(("package/svg/a", "package/svg/b")) and n.endswith(".svg"))
    put("D45-rnd", "S", "random-3m.bin", 0, random.Random(4501).randbytes(3 << 20))
elif WHICH == "holdout":
    versioned("H45-quill", "quill", ["2.0.0", "2.0.1", "2.0.2", "2.0.3"])
    versioned("H45-gsap", "gsap", ["3.12.2", "3.12.3", "3.12.4", "3.12.5"])
    versioned("H45-mermaid", "mermaid", ["11.0.0", "11.1.0", "11.2.0", "11.3.0"])
    collection("H45-fa", "@fortawesome/fontawesome-free", ["6.5.2", "6.6.0"], lambda n: n.startswith("package/svgs/solid/") and n.endswith(".svg"))
    put("H45-rnd", "S", "random-3m.bin", 0, random.Random(4502).randbytes(3 << 20))
with open(OUT / f"manifest-{WHICH}.tsv", "w") as f:
    f.write("family\tkind\tname\tvi\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault(r[0], [0, 0]); fam[r[0]][0] += 1; fam[r[0]][1] += r[4]
for f, (n, b) in fam.items(): print(f"{f}\t{n} objects\t{b} B")
