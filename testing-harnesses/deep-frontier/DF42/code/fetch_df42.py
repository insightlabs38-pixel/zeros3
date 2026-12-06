#!/usr/bin/env python3
"""DF42 fresh holdout (frozen in FROZEN.md before it is first fetched): bounded, version-pinned public inputs
(npm registry, PyPI) plus seeded random controls. Every wire file is checked against the registry's published
digest (npm sha512 integrity, PyPI sha256); every extracted object is recorded with its SHA-256 in
OUT/manifest.tsv (family, split, kind, name, size, sha256) in the DF33 panel layout (OUT/family/name).
usage: python3 -I fetch_df42.py OUT
Kinds: V = one key, several versions (list order = version order); C = one object per file; S = single."""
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
def put(family, kind, name, data):
    dst = OUT / family / name; dst.parent.mkdir(parents=True, exist_ok=True); dst.write_bytes(data)
    rows.append((family, "h42", kind, name, len(data), hashlib.sha256(data).hexdigest()))

def versioned_any(family, pkg, members, vers):
    for v in vers:  # first member present in the version's tarball; a version with none is skipped and logged
        t = npm_tgz(pkg, v)
        for m in members:
            hit = tar_members(t, lambda n, m=m: n == m)
            if hit:
                put(family, "V", f"{Path(m).name}@{v}", hit[0][1]); break
        else:
            print("skip", family, pkg, v, file=sys.stderr)

# binary collection (cross-object XD between unrelated native extensions)
for pkg, v in [("orjson", "3.10.12"), ("pydantic-core", "2.27.2"), ("msgpack", "1.1.0"), ("lxml", "5.3.0"),
               ("regex", "2024.11.6"), ("pyyaml", "6.0.2"), ("markupsafe", "3.0.2"), ("zstandard", "0.23.0")]:
    for n, d in wheel(pkg, v):
        put("hb-bin", "C", f"{pkg}@{v}/{n}", d)
# binary history (one extension across versions)
for v in ["3.10.10", "3.10.11", "3.10.12", "3.10.13"]:
    (n, d), = [x for x in wheel("orjson", v) if "orjson" in x[0]]
    put("hb-ver", "V", f"{Path(n).name.split('.')[0]}.so@{v}", d)
# large windowed history (> authWindowMin)
versioned_any("hz-swc", "@swc/core-linux-x64-gnu", ["package/swc.linux-x64-gnu.node"], ["1.10.1", "1.10.4", "1.10.7"])
# text history, multi-frame and nested
versioned_any("ht-ts", "typescript", ["package/lib/typescript.js"], ["5.6.2", "5.6.3", "5.7.2", "5.7.3"])
versioned_any("hv-vue", "vue", ["package/dist/vue.global.js"], ["3.5.10", "3.5.11", "3.5.12", "3.5.13"])
# neutral controls: small source collection and incompressible singles
for pkg, v in [("lodash-es", "4.17.21"), ("immer", "10.1.1"), ("zod", "3.24.1")]:
    for n, d in tar_members(npm_tgz(pkg, v)):
        put("hc-npm", "C", f"{pkg}@{v}/{n.split('/', 1)[1]}", d)
r = random.Random(4242)
for i in range(4):
    put("hc-rnd", "C", f"rnd-{i}.bin", r.randbytes(1 << 20))

with open(OUT / "manifest.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for x in rows: f.write("\t".join(map(str, x)) + "\n")
fam = {}
for x in rows: fam.setdefault(x[0], [0, 0]); fam[x[0]][0] += 1; fam[x[0]][1] += x[4]
for k, (n, b) in fam.items(): print(f"{k}\t{n} objects\t{b} B")
