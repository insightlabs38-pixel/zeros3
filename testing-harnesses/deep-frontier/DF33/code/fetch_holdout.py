#!/usr/bin/env python3
"""DF33 holdout panel (derived from audit F15 code/fetch_panel.py): bounded, version-pinned public inputs (npm registry, PyPI, Hugging Face) plus a seeded random
control. Every wire file is checked against the registry's published digest (npm sha512 integrity, PyPI
sha256) and every extracted object is recorded with its SHA-256 in OUT/manifest.tsv.
usage: python3 -I fetch_panel.py OUT
Families: V = one key, several versions; C = a single-version collection (one object per file); S = single.
split dev is used for screening and tuning; holdout is frozen and used once for confirmation."""
import base64, hashlib, io, json, random, subprocess, sys, tarfile, zipfile
from pathlib import Path

OUT = Path(sys.argv[1]); OUT.mkdir(parents=True, exist_ok=True)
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

def wheel(pkg, ver, want=lambda n: n.endswith(".so")):
    meta = json.loads(curl(f"https://pypi.org/pypi/{pkg}/{ver}/json"))
    c = [u for u in meta["urls"] if "cp312" in u["filename"] and "manylinux" in u["filename"] and "x86_64" in u["filename"] and "musl" not in u["filename"]]
    c.sort(key=lambda u: len(u["filename"])); u = c[0]
    p = CACHE / u["filename"]
    data = p.read_bytes() if p.exists() else curl(u["url"])
    assert hashlib.sha256(data).hexdigest() == u["digests"]["sha256"], (pkg, ver)
    p.write_bytes(data)
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        return [(n, z.read(n)) for n in sorted(z.namelist()) if want(n)]

def tar_members(data, want=lambda n: True):
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as t:
        return [(m.name, t.extractfile(m).read()) for m in sorted(t.getmembers(), key=lambda m: m.name) if m.isfile() and want(m.name)]

rows = []
def put(family, split, kind, name, data):
    dst = OUT / family / name; dst.parent.mkdir(parents=True, exist_ok=True); dst.write_bytes(data)
    rows.append((family, split, kind, name, len(data), hashlib.sha256(data).hexdigest()))

def versioned(family, split, pkg, member, vers, label=None):
    for v in vers:
        (n, d), = tar_members(npm_tgz(pkg, v), lambda n: n == member)
        put(family, split, "V", f"{label or Path(member).name}@{v}", d)

def collection(family, split, pkgs, want=lambda n: True):
    for pkg, v in pkgs:
        for n, d in tar_members(npm_tgz(pkg, v), want):
            put(family, split, "C", f"{pkg}@{v}/{n.split('/', 1)[1]}", d)


def vcollection(family, split, pkg, vers, want=lambda n: True):
    """ordinary source history: every member of each version under its path, oldest version first"""
    for v in vers:
        for n, d in tar_members(npm_tgz(pkg, v), want):
            put(family, split, "V", f"{n.split('/', 1)[1]}@{v}", d)

# ---------------- DF33 holdout (frozen; families unused by F15 and F17)
collection("h-npm", "holdout", [("rxjs", "7.8.1"), ("date-fns", "4.1.0"), ("socket.io", "4.8.1"), ("eslint", "9.17.0"),
    ("webpack", "5.97.1"), ("ramda", "0.30.1"), ("yup", "1.6.1"), ("knex", "3.1.0")])
collection("h-json", "holdout", [("cldr-localenames-full", "46.0.0")], lambda n: n.endswith(".json"))
for pkg, v in [("rapidfuzz", "3.11.0"), ("pymongo", "4.10.1"), ("sqlalchemy", "2.0.36"), ("greenlet", "3.1.1"),
               ("psycopg2-binary", "2.9.10"), ("pyzmq", "26.2.0")]:
    for n, d in wheel(pkg, v):
        put("h-bin", "holdout", "C", f"{pkg}@{v}/{n}", d)
versioned("h-ver", "holdout", "react-dom", "package/cjs/react-dom.development.js", ["18.0.0", "18.1.0", "18.2.0", "18.3.1"])
vcollection("h-src", "holdout", "express", ["4.18.0", "4.19.0", "4.20.0", "4.21.0"])
collection("h-mix", "holdout", [("@types/node", "22.10.2")], lambda n: n.endswith(".d.ts"))
for n, d in wheel("ujson", "5.9.0"):
    put("h-mix", "holdout", "C", f"ujson@5.9.0/{n}", d)
put("h-mix", "holdout", "S", "random-1m.bin", random.Random(33).randbytes(1 << 20))
put("h-rnd", "holdout", "S", "random-3m.bin", random.Random(3333).randbytes(3 << 20))
for pkg, v in [("rxjs", "7.8.1"), ("ramda", "0.30.1")]:
    put("h-rnd", "holdout", "C", f"{pkg}-{v}.tgz", npm_tgz(pkg, v))

with open(OUT / "manifest.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault((r[0], r[1]), [0, 0]); fam[(r[0], r[1])][0] += 1; fam[(r[0], r[1])][1] += r[4]
for (f, s), (n, b) in fam.items(): print(f"{f}\t{s}\t{n} objects\t{b} B")
