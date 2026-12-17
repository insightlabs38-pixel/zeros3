#!/usr/bin/env python3
"""DF41 workload (adapted from F19 fetch_f19.py at audit/df-f7-f14 4e8644d): bounded, version-pinned public inputs (npm registry) plus seeded random and small controls.
Every wire file is checked against the registry's published sha512 integrity; every extracted object is recorded
with its SHA-256 in OUT/manifest-<split>.tsv (family, split, kind, name, size, sha256).
usage: python3 -I fetch_df41.py OUT h41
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

if SPLIT == "h41":  # DF41 fresh holdout, frozen in FROZEN.md before this split was first fetched
    def versioned_any(family, pkg, members, vers):
        for v in vers:  # first member path present in the version's tarball; a version with none is skipped and logged
            t = npm_tgz(pkg, v)
            for m in members:
                hit = tar_members(t, lambda n, m=m: n == m)
                if hit:
                    put(family, "V", f"{Path(m).name}@{v}", hit[0][1]); break
            else:
                print("skip", family, pkg, v, file=sys.stderr)
    versioned_any("rsp-node", "@rspack/binding-linux-x64-gnu", ["package/rspack.linux-x64-gnu.node"], ["2.3.0", "2.3.1", "2.3.2", "2.3.3"])
    versioned_any("esw-wasm", "esbuild-wasm", ["package/esbuild.wasm"], ["0.27.2", "0.27.3", "0.27.4", "0.27.5", "0.27.7", "0.28.0"])
    versioned_any("sass-js", "sass", ["package/sass.dart.js"], ["1.106.0", "1.106.1", "1.107.0", "1.107.1", "1.108.0", "1.108.1"])
    versioned_any("mdi-json", "@iconify-json/mdi", ["package/icons.json"], ["1.1.67", "1.1.68", "1.2.0", "1.2.1", "1.2.2", "1.2.3"])
    collection("npmC", [("zx", "8.3.2"), ("ky", "1.7.4"), ("nanoid", "5.0.9"), ("valibot", "1.0.0"), ("hono", "4.6.16"),
        ("fp-ts", "2.16.9"), ("superstruct", "2.0.2"), ("ohash", "1.1.4"), ("defu", "6.1.4"), ("pathe", "2.0.1"), ("ufo", "1.5.4"),
        ("citty", "0.1.6"), ("consola", "3.3.3")])
    controls(4101)
else:
    sys.exit("unknown split " + SPLIT)


with open(OUT / f"manifest-{SPLIT}.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows:
        f.write("\t".join(map(str, r)) + "\n")
print(len(rows), sum(r[4] for r in rows))
