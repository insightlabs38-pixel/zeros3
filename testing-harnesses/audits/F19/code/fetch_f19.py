#!/usr/bin/env python3
"""F19 workload: bounded, version-pinned public inputs (npm registry) plus seeded random and small controls.
Every wire file is checked against the registry's published sha512 integrity; every extracted object is recorded
with its SHA-256 in OUT/manifest-<split>.tsv (family, split, kind, name, size, sha256).
usage: python3 -I fetch_f19.py OUT dev|holdout
Kinds: V = one key, several versions (list order = version order); C = one object per file.
dev reuses F18's dev selection (screening and tuning); holdout is frozen in HOLDOUT.md before it is fetched."""
import base64, hashlib, io, json, random, subprocess, sys, tarfile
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

if SPLIT == "dev":  # identical to F18's dev split (fetch_f18.py dev), so F18 receipts are comparable
    versioned("ts-js", "typescript", "package/lib/typescript.js", ["5.4.5", "5.5.4", "5.6.3", "5.7.3", "5.8.3", "5.9.3"])
    versioned("esb-elf", "@esbuild/linux-x64", "package/bin/esbuild", ["0.23.0", "0.23.1", "0.24.0", "0.24.1", "0.24.2", "0.25.0"])
    versioned("mime-json", "mime-db", "package/db.json", ["1.47.0", "1.48.0", "1.49.0", "1.50.0", "1.51.0", "1.52.0", "1.53.0", "1.54.0"])
    collection("npmA", [("express", "4.21.2"), ("react", "18.3.1"), ("axios", "1.7.9"), ("commander", "12.1.0"),
        ("debug", "4.4.0"), ("semver", "7.6.3"), ("yargs", "17.7.2"), ("uuid", "11.0.3"), ("moment", "2.30.1"),
        ("dayjs", "1.11.13"), ("ws", "8.18.0"), ("redux", "5.0.1"), ("jquery", "3.7.1"), ("underscore", "1.13.7")])
    for pkg, v in [("typescript", "5.8.3"), ("typescript", "5.9.3"), ("express", "4.21.2"), ("moment", "2.30.1")]:
        put("tgz", "C", f"{pkg}-{v}.tgz", npm_tgz(pkg, v))
    controls(1801)
elif SPLIT == "holdout":  # frozen in HOLDOUT.md before this branch first ran
    def versioned_any(family, pkg, members, vers):
        for v in vers:  # first member path present in the version's tarball; a version with none is skipped and logged
            t = npm_tgz(pkg, v)
            for m in members:
                hit = tar_members(t, lambda n, m=m: n == m)
                if hit:
                    put(family, "V", f"{Path(m).name}@{v}", hit[0][1]); break
            else:
                print("skip", family, pkg, v, file=sys.stderr)
    versioned_any("ng-mjs", "@angular/core", ["package/fesm2022/core.mjs"], ["22.2.3", "22.2.4", "22.2.5", "22.2.6", "22.2.7", "22.3.0"])
    versioned_any("pdfw-js", "pdfjs-dist", ["package/build/pdf.worker.mjs", "package/build/pdf.worker.js"],
                  ["5.4.449", "5.4.530", "5.4.624", "5.5.207", "5.6.205", "5.7.284"])
    versioned_any("e2c-json", "electron-to-chromium", ["package/full-chromium-versions.json", "package/full-versions.json"],
                  [f"1.5.{n}" for n in range(490, 500)])
    versioned_any("swc-node", "@swc/core-linux-x64-gnu", ["package/swc.linux-x64-gnu.node"], ["1.16.17", "1.16.18", "1.16.20"])
    collection("npmB", [("zod", "4.6.7"), ("preact", "11.2.0"), ("immer", "11.2.14"), ("yaml", "2.9.1"), ("semver", "7.8.6"),
        ("rxjs", "7.8.2")])
    for pkg, v in [("zod", "4.6.6"), ("preact", "11.1.1"), ("yaml", "2.9.0"), ("semver", "7.8.5")]:
        put("tgz", "C", f"{pkg}-{v}.tgz", npm_tgz(pkg, v))
    controls(1901)
else:
    sys.exit("unknown split")

with open(OUT / f"manifest-{SPLIT}.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows:
        f.write("\t".join(map(str, r)) + "\n")
print(len(rows), sum(r[4] for r in rows))
