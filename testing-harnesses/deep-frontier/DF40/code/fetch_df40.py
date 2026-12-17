#!/usr/bin/env python3
"""DF40 copy of DF35's fetch (itself F16's fetch_f16.py, audit/df-f7-f14 4e8644d3), plus the df40 holdout set.
F16 panel: bounded, version-pinned public inputs. Dev families reuse F15's dev pins (npm registry,
Hugging Face, seeded random); the F16 holdout set (H*) was chosen before any F16 result was seen (acceptance: HOLDOUT.md)
and uses packages F15 never fetched. Every wire file is checked against the registry's published digest
(npm sha512 integrity) and every extracted object is recorded with its SHA-256 in OUT/manifest.tsv.
usage: python3 -I fetch_f16.py OUT [dev|holdout|holdout2|all]"""
import base64, hashlib, io, json, random, subprocess, sys, tarfile
from pathlib import Path

OUT = Path(sys.argv[1]); OUT.mkdir(parents=True, exist_ok=True)
WHICH = sys.argv[2] if len(sys.argv) > 2 else "dev"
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

if WHICH in ("dev", "all"):
    # identical pins to F15 dev (testing-harnesses/audits/F15/code/fetch_panel.py)
    versioned("ts-js", "dev", "typescript", "package/lib/typescript.js", ["5.6.3", "5.7.3", "5.8.3", "5.9.3"])
    collection("npmA", "dev", [("express", "4.21.2"), ("react", "18.3.1"), ("axios", "1.7.9"), ("commander", "12.1.0"),
        ("debug", "4.4.0"), ("semver", "7.6.3"), ("yargs", "17.7.2"), ("uuid", "11.0.3"), ("moment", "2.30.1"),
        ("dayjs", "1.11.13"), ("ws", "8.18.0"), ("redux", "5.0.1"), ("jquery", "3.7.1"), ("underscore", "1.13.7"),
        ("bluebird", "3.7.2"), ("async", "3.2.6"), ("minimist", "1.2.8"), ("glob", "11.0.0"), ("chalk", "5.3.0")])
    collection("jsonA", "dev", [("caniuse-db", "1.0.30001700")], lambda n: n.startswith("package/features-json/"))
    put("rnd", "dev", "S", "random-4m.bin", random.Random(15).randbytes(4 << 20))
if WHICH in ("holdout", "all"):
    # F16 holdout: chosen here before any F16 measurement; metrics and acceptance frozen in HOLDOUT.md before this fetch.
    collection("H-npm", "holdout", [("rxjs", "7.8.1"), ("date-fns", "4.1.0"), ("core-js", "3.39.0"), ("ramda", "0.30.1"),
        ("yup", "1.6.1"), ("prettier", "3.4.2"), ("eslint", "9.17.0"), ("typeorm", "0.3.20")])
    collection("H-json", "holdout", [("@mdn/browser-compat-data", "5.6.26")], lambda n: n.endswith(".json"))
    versioned("H-ver", "holdout", "three", "package/build/three.module.js", ["0.169.0", "0.170.0", "0.171.0", "0.172.0"])
if WHICH == "holdout2":
    # Supplementary holdout (HOLDOUT.md, deviation D1): H-json turned out to be 2 objects (one 15.8 MB data.json), so a
    # small-JSON collection was added after that fetch and before any holdout measurement.
    collection("H-json2", "holdout", [("cldr-numbers-full", "45.0.0")], lambda n: n.endswith(".json"))

if WHICH == "df35":
    # DF35 fresh holdout: chosen and committed (FROZEN.md) before this fetch.
    collection("D-npm", "holdout", [("lodash-es", "4.17.21"), ("@babel/runtime", "7.26.0"), ("zod", "3.24.1"),
        ("@types/node", "22.10.2"), ("ajv", "8.17.1")])
if WHICH == "df40":
    # DF40 fresh holdout: chosen and committed (FROZEN.md) before this fetch; none of these packages was fetched by
    # F15, F16, DF35 or DF40 development.
    collection("H40-npm", "holdout", [("vue", "3.5.13"), ("lit", "3.2.1"), ("immer", "10.1.1"), ("luxon", "3.5.0"),
        ("marked", "15.0.4"), ("handlebars", "4.7.8"), ("socket.io", "4.8.1"), ("mongoose", "8.9.0")])
    collection("H40-json", "holdout", [("cldr-dates-full", "45.0.0")], lambda n: n.endswith(".json"))
with open(OUT / f"manifest-{WHICH}.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault((r[0], r[1]), [0, 0]); fam[(r[0], r[1])][0] += 1; fam[(r[0], r[1])][1] += r[4]
for (f, s), (n, b) in fam.items(): print(f"{f}\t{s}\t{n} objects\t{b} B")
