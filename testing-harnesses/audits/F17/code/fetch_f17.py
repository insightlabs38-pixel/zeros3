#!/usr/bin/env python3
"""F17 panel: bounded, version-pinned public inputs (npm registry, PyPI). Helpers copied from F15's
code/fetch_panel.py (same digest checks: npm sha512 integrity, PyPI sha256); every extracted object is recorded
with its SHA-256 in OUT/manifest-<split>.tsv. Dev collections reuse F15's dev pins; the holdout (H17-*) uses
packages no earlier batch fetched and was frozen in HOLDOUT.md before this script fetched it.
usage: python3 -I fetch_f17.py OUT dev|dev2|holdout
Kinds: V = one key, several versions; C = a single-version collection (one object per file)."""
import base64, hashlib, io, json, subprocess, sys, tarfile, zipfile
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

def wheel(pkg, ver, want=lambda n: n.endswith(".so")):
    meta = json.loads(curl(f"https://pypi.org/pypi/{pkg}/{ver}/json"))
    c = [u for u in meta["urls"] if "cp312" in u["filename"] and "manylinux" in u["filename"] and "x86_64" in u["filename"] and "musl" not in u["filename"]]
    if not c:  # abi3-only packages (holdout deviation recorded in HOLDOUT.md): the abi3 manylinux x86_64 wheel
        c = [u for u in meta["urls"] if "abi3" in u["filename"] and "manylinux" in u["filename"] and "x86_64" in u["filename"] and "musl" not in u["filename"]]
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

def wheels(family, split, pins):
    for pkg, v in pins:
        for n, d in wheel(pkg, v):
            put(family, split, "C", f"{pkg}@{v}/{n}", d)

if WHICH == "dev":
    # F15 dev pins (testing-harnesses/audits/F15/code/fetch_panel.py)
    collection("npmA", "dev", [("express", "4.21.2"), ("react", "18.3.1"), ("axios", "1.7.9"), ("commander", "12.1.0"),
        ("debug", "4.4.0"), ("semver", "7.6.3"), ("yargs", "17.7.2"), ("uuid", "11.0.3"), ("moment", "2.30.1"),
        ("dayjs", "1.11.13"), ("ws", "8.18.0"), ("redux", "5.0.1"), ("jquery", "3.7.1"), ("underscore", "1.13.7"),
        ("bluebird", "3.7.2"), ("async", "3.2.6"), ("minimist", "1.2.8"), ("glob", "11.0.0"), ("chalk", "5.3.0")])
    collection("jsonA", "dev", [("caniuse-db", "1.0.30001700")], lambda n: n.startswith("package/features-json/"))
    wheels("binA", "dev", [("orjson", "3.10.12"), ("pydantic-core", "2.27.1"), ("regex", "2024.11.6"), ("msgpack", "1.1.0"),
        ("pyyaml", "6.0.2"), ("ujson", "5.10.0"), ("rpds-py", "0.22.3"), ("charset-normalizer", "3.4.0"),
        ("cffi", "1.17.1"), ("aiohttp", "3.11.10"), ("frozenlist", "1.5.0"), ("yarl", "1.18.3"),
        ("multidict", "6.1.0"), ("propcache", "0.2.1"), ("simplejson", "3.19.3"), ("markupsafe", "3.0.2")])
    # F17 dev version series (lifetime track): jquery's dist file over 8 releases, typescript.js over 4 (F15 pin)
    versioned("jq-ver", "dev", "jquery", "package/dist/jquery.js", ["3.3.1", "3.4.0", "3.4.1", "3.5.0", "3.5.1", "3.6.0", "3.6.4", "3.7.1"])
    versioned("ts-js", "dev", "typescript", "package/lib/typescript.js", ["5.6.3", "5.7.3", "5.8.3", "5.9.3"])
elif WHICH == "dev2":
    # F17 dev rolling-retention series (added after the first lifetime results; dev only, overlaps jq-ver)
    versioned("jq-roll", "dev2", "jquery", "package/dist/jquery.js", ["3.0.0", "3.1.0", "3.1.1", "3.2.0", "3.2.1", "3.3.0",
        "3.3.1", "3.4.0", "3.4.1", "3.5.0", "3.5.1", "3.6.0", "3.6.1", "3.6.2", "3.6.3", "3.6.4", "3.7.0", "3.7.1"])
    versioned("vue-roll", "dev2", "vue", "package/dist/vue.js", ["2.6.10", "2.6.11", "2.6.12", "2.6.13", "2.6.14", "2.7.0",
        "2.7.2", "2.7.4", "2.7.6", "2.7.8", "2.7.10", "2.7.12", "2.7.13", "2.7.14", "2.7.15", "2.7.16"])
elif WHICH == "holdout":
    # Frozen in HOLDOUT.md before this fetch; no package below was fetched by F15 or F16.
    collection("H17-npm", "holdout", [("lit", "3.2.1"), ("preact", "10.25.4"), ("chart.js", "4.4.7"), ("d3", "7.9.0"),
        ("graphql", "16.10.0"), ("ajv", "8.17.1"), ("pino", "9.6.0"), ("fastify", "5.2.0"), ("mongoose", "8.9.3"),
        ("svelte", "5.16.0")])
    collection("H17-json", "holdout", [("cldr-dates-full", "45.0.0")], lambda n: n.endswith(".json"))
    wheels("H17-bin", "holdout", [("psutil", "6.1.1"), ("bcrypt", "4.2.1"), ("lz4", "4.3.3"), ("xxhash", "3.5.0"),
        ("mmh3", "5.0.1"), ("ruamel.yaml.clib", "0.2.12"), ("kiwisolver", "1.4.8"), ("brotli", "1.1.0")])
    versioned("H17-ver", "holdout", "lodash", "package/lodash.js", ["4.17.10", "4.17.11", "4.17.15", "4.17.19", "4.17.20", "4.17.21"])
else:
    sys.exit("usage: fetch_f17.py OUT dev|dev2|holdout")

with open(OUT / f"manifest-{WHICH}.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault((r[0], r[1]), [0, 0]); fam[(r[0], r[1])][0] += 1; fam[(r[0], r[1])][1] += r[4]
for (f, s), (n, b) in fam.items(): print(f"{f}\t{s}\t{n} objects\t{b} B")
