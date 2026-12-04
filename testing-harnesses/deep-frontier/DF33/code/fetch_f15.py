#!/usr/bin/env python3
"""F15 panel: bounded, version-pinned public inputs (npm registry, PyPI, Hugging Face) plus a seeded random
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

# ---------------- dev
versioned("ts-js", "dev", "typescript", "package/lib/typescript.js", ["5.6.3", "5.7.3", "5.8.3", "5.9.3"])
versioned("esb-elf", "dev", "@esbuild/linux-x64", "package/bin/esbuild", ["0.24.0", "0.24.1", "0.24.2", "0.25.0"])
collection("npmA", "dev", [("express", "4.21.2"), ("react", "18.3.1"), ("axios", "1.7.9"), ("commander", "12.1.0"),
    ("debug", "4.4.0"), ("semver", "7.6.3"), ("yargs", "17.7.2"), ("uuid", "11.0.3"), ("moment", "2.30.1"),
    ("dayjs", "1.11.13"), ("ws", "8.18.0"), ("redux", "5.0.1"), ("jquery", "3.7.1"), ("underscore", "1.13.7"),
    ("bluebird", "3.7.2"), ("async", "3.2.6"), ("minimist", "1.2.8"), ("glob", "11.0.0"), ("chalk", "5.3.0")])
collection("jsonA", "dev", [("caniuse-db", "1.0.30001700")], lambda n: n.startswith("package/features-json/"))
for pkg, v in [("orjson", "3.10.12"), ("pydantic-core", "2.27.1"), ("regex", "2024.11.6"), ("msgpack", "1.1.0"),
               ("pyyaml", "6.0.2"), ("ujson", "5.10.0"), ("rpds-py", "0.22.3"), ("charset-normalizer", "3.4.0"),
               ("cffi", "1.17.1"), ("aiohttp", "3.11.10"), ("frozenlist", "1.5.0"), ("yarl", "1.18.3"),
               ("multidict", "6.1.0"), ("propcache", "0.2.1"), ("simplejson", "3.19.3"), ("markupsafe", "3.0.2")]:
    for n, d in wheel(pkg, v):
        put("binA", "dev", "C", f"{pkg}@{v}/{n}", d)
bert = curl("https://huggingface.co/prajjwal1/bert-tiny/resolve/main/pytorch_model.bin")
assert hashlib.sha256(bert).hexdigest() == "dab2c2bddcfb48ea430ef63fd76d46d67d704487844d967256a50dd7d7fd0a66"
put("bert", "dev", "S", "bert-tiny.bin", bert)
put("rnd", "dev", "S", "random-4m.bin", random.Random(15).randbytes(4 << 20))
for pkg, v in [("express", "4.21.2"), ("axios", "1.7.9"), ("moment", "2.30.1"), ("jquery", "3.7.1"), ("glob", "11.0.0")]:
    put("tgz", "dev", "C", f"{pkg}-{v}.tgz", npm_tgz(pkg, v))

# ---------------- holdout (frozen; not opened before confirmation)
versioned("can-json", "holdout", "caniuse-db", "package/data.json", ["1.0.30001720", "1.0.30001750", "1.0.30001780", "1.0.30001800"], "caniuse.json")
versioned("rollup-node", "holdout", "@rollup/rollup-linux-x64-gnu", "package/rollup.linux-x64-gnu.node", ["4.28.0", "4.28.1", "4.29.0", "4.29.1"])
collection("npmB", "holdout", [("lodash-es", "4.17.21"), ("vue", "3.5.13"), ("@babel/parser", "7.26.3"), ("mocha", "10.8.2"),
    ("zod", "3.24.1"), ("immer", "10.1.1"), ("luxon", "3.5.0"), ("marked", "15.0.4"), ("handlebars", "4.7.8")])
collection("jsonB", "holdout", [("cldr-numbers-full", "46.0.0")], lambda n: n.endswith(".json"))
for pkg, v in [("lxml", "5.3.0"), ("zstandard", "0.23.0"), ("numpy", "2.2.0")]:
    for n, d in wheel(pkg, v):
        put("binB", "holdout", "C", f"{pkg}@{v}/{n}", d)

with open(OUT / "manifest.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault((r[0], r[1]), [0, 0]); fam[(r[0], r[1])][0] += 1; fam[(r[0], r[1])][1] += r[4]
for (f, s), (n, b) in fam.items(): print(f"{f}\t{s}\t{n} objects\t{b} B")
