#!/usr/bin/env python3
"""F18 workload: bounded, version-pinned public inputs (npm registry, PyPI) plus seeded random and small controls.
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

if SPLIT == "dev":
    versioned("ts-js", "typescript", "package/lib/typescript.js", ["5.4.5", "5.5.4", "5.6.3", "5.7.3", "5.8.3", "5.9.3"])
    versioned("esb-elf", "@esbuild/linux-x64", "package/bin/esbuild", ["0.23.0", "0.23.1", "0.24.0", "0.24.1", "0.24.2", "0.25.0"])
    versioned("mime-json", "mime-db", "package/db.json", ["1.47.0", "1.48.0", "1.49.0", "1.50.0", "1.51.0", "1.52.0", "1.53.0", "1.54.0"])
    collection("npmA", [("express", "4.21.2"), ("react", "18.3.1"), ("axios", "1.7.9"), ("commander", "12.1.0"),
        ("debug", "4.4.0"), ("semver", "7.6.3"), ("yargs", "17.7.2"), ("uuid", "11.0.3"), ("moment", "2.30.1"),
        ("dayjs", "1.11.13"), ("ws", "8.18.0"), ("redux", "5.0.1"), ("jquery", "3.7.1"), ("underscore", "1.13.7")])
    for pkg, v in [("typescript", "5.8.3"), ("typescript", "5.9.3"), ("express", "4.21.2"), ("moment", "2.30.1")]:
        put("tgz", "C", f"{pkg}-{v}.tgz", npm_tgz(pkg, v))
    controls(1801)
elif SPLIT == "holdout":
    versioned("vue-js", "vue", "package/dist/vue.global.js", ["3.3.4", "3.3.13", "3.4.15", "3.4.38", "3.5.0", "3.5.13"])
    versioned("rdom-js", "react-dom", "package/cjs/react-dom.development.js", ["17.0.0", "17.0.1", "17.0.2", "18.0.0", "18.1.0", "18.2.0", "18.3.1"])
    versioned("lcss-node", "lightningcss-linux-x64-gnu", "package/lightningcss.linux-x64-gnu.node", ["1.25.1", "1.26.0", "1.27.0", "1.28.0", "1.28.1", "1.28.2"])
    versioned("bcd-json", "@mdn/browser-compat-data", "package/data.json", ["5.6.0", "5.6.5", "5.6.10", "5.6.15", "5.6.20", "5.6.25"])
    collection("npmC", [("rxjs", "7.8.1"), ("validator", "13.12.0"), ("yup", "1.6.1"), ("esprima", "4.0.1"),
        ("acorn", "8.14.0"), ("katex", "0.16.18")])
    for pkg, v in [("vue", "3.5.13"), ("react-dom", "18.3.1"), ("rxjs", "7.8.1"), ("katex", "0.16.18")]:
        put("tgz", "C", f"{pkg}-{v}.tgz", npm_tgz(pkg, v))
    controls(1802)
elif SPLIT == "holdout2":  # frozen in HOLDOUT.md (second holdout) before it was fetched
    versioned("three-js", "three", "package/build/three.module.js", ["0.160.0", "0.161.0", "0.162.0", "0.163.0", "0.164.1", "0.165.0"])
    versioned("lodash-js", "lodash", "package/lodash.js", ["4.17.4", "4.17.10", "4.17.11", "4.17.15", "4.17.20", "4.17.21"])
    versioned("rollup-node", "@rollup/rollup-linux-x64-gnu", "package/rollup.linux-x64-gnu.node", ["4.20.0", "4.21.0", "4.22.0", "4.24.0", "4.27.0", "4.28.0"])
    versioned("chart-js", "chart.js", "package/dist/chart.umd.js", ["4.4.0", "4.4.1", "4.4.2", "4.4.3", "4.4.4", "4.4.7"])
    versioned("tsdom-dts", "typescript", "package/lib/lib.dom.d.ts", ["5.0.4", "5.1.6", "5.2.2", "5.3.3", "5.4.2", "5.5.2"])
else:
    sys.exit("split must be dev, holdout or holdout2")

with open(OUT / f"manifest-{SPLIT}.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault(r[0], [0, 0]); fam[r[0]][0] += 1; fam[r[0]][1] += r[4]
tot = 0
for f_, (n, b) in fam.items(): print(f"{f_}\t{n} objects\t{b} B"); tot += b
print("total", tot)
