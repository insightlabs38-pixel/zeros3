#!/usr/bin/env python3
"""DF34 fresh holdout (split df34, frozen in DF34/FROZEN.md before the first fetch); helpers are F18's
fetch_f18.py unchanged. Original F18 docstring follows.
F18 workload: bounded, version-pinned public inputs (npm registry, PyPI) plus seeded random and small controls.
Every wire file is checked against the registry's published digest (npm sha512 integrity, PyPI sha256); every
extracted object is recorded with its SHA-256 in OUT/manifest-<split>.tsv.
usage: python3 -I fetch_f18.py OUT dev|holdout|holdout2
Kinds: V = one key, several versions (ingest order = version order); C = one object per file; S = single.
The dev split is used for screening and tuning; the holdout split was frozen in HOLDOUT.md before it was fetched."""
import base64, hashlib, io, json, random, subprocess, sys, tarfile, zipfile
from pathlib import Path

OUT = Path(sys.argv[1]); SPLIT = sys.argv[2]; OUT.mkdir(parents=True, exist_ok=True)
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

def tar_members(data, want=lambda n: True):
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as t:
        return [(m.name, t.extractfile(m).read()) for m in sorted(t.getmembers(), key=lambda m: m.name) if m.isfile() and want(m.name)]

rows = []
def put(family, kind, name, data):
    dst = OUT / SPLIT / family / name; dst.parent.mkdir(parents=True, exist_ok=True); dst.write_bytes(data)
    rows.append((family, SPLIT, kind, name, len(data), hashlib.sha256(data).hexdigest()))

def versioned(family, pkg, member, vers, label=None):
    for v in vers:
        (n, d), = tar_members(npm_tgz(pkg, v), lambda n: n == member)
        put(family, "V", f"{label or Path(member).name}@{v}", d)

def collection(family, pkgs, want=lambda n: True):
    for pkg, v in pkgs:
        for n, d in tar_members(npm_tgz(pkg, v), want):
            put(family, "C", f"{pkg}@{v}/{n.split('/', 1)[1]}", d)

def controls(seed):
    r = random.Random(seed)
    for i in range(16):
        put("rnd", "C", f"rnd-{i:02d}.bin", r.randbytes(1 << 20))
    for i in range(256):
        if i % 2 == 0:
            d = r.randbytes(4096)
        else:
            w = r.randbytes(64); d = (w * 64)[:4096]
        put("small", "C", f"small-{i:03d}.bin", d)

if SPLIT == "df34":
    def versioned_any(family, pkg, members, vers):
        for v in vers:  # a version or member that does not exist is skipped and logged (a recorded deviation)
            try:
                t = npm_tgz(pkg, v)
            except Exception as e:
                print("skip", family, pkg, v, repr(e)[:80], file=sys.stderr); continue
            for m in members:
                hit = tar_members(t, lambda n, m=m: n == m)
                if hit:
                    put(family, "V", f"{Path(m).name}@{v}", hit[0][1]); break
            else:
                print("skip", family, pkg, v, "no member", file=sys.stderr)
    versioned_any("ech-js", "echarts", ["package/dist/echarts.js"], ["5.4.3", "5.5.0", "5.5.1", "5.6.0", "6.0.0", "6.1.0"])
    versioned_any("bab-js", "@babel/standalone", ["package/babel.js"], ["7.25.9", "7.26.0", "7.26.9", "7.27.0", "7.28.0", "7.29.0"])
    versioned_any("tw-node", "@tailwindcss/oxide-linux-x64-gnu", ["package/tailwindcss-oxide.linux-x64-gnu.node"],
                  ["4.0.0", "4.0.5", "4.0.9", "4.0.14", "4.1.0", "4.1.4"])
    versioned_any("emoji-json", "emoji-datasource", ["package/emoji.json"], ["15.0.0", "15.0.1", "15.1.0", "15.1.1", "15.1.2", "16.0.0"])
    collection("npmE", [("highlight.js", "11.10.0"), ("immutable", "5.0.3"), ("mobx", "6.13.5")])
    for pkg, v in [("echarts", "5.6.0"), ("highlight.js", "11.10.0")]:
        put("tgz", "C", f"{pkg}-{v}.tgz", npm_tgz(pkg, v))
    controls(3401)
else:
    sys.exit("split must be df34")

with open(OUT / f"manifest-{SPLIT}.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault(r[0], [0, 0]); fam[r[0]][0] += 1; fam[r[0]][1] += r[4]
tot = 0
for f_, (n, b) in fam.items(): print(f"{f_}\t{n} objects\t{b} B"); tot += b
print("total", tot)
