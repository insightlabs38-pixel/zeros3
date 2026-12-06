#!/usr/bin/env python3
"""DF46 copy of DF44's fetch_df44.py (itself a copy of DF35's fetch_df35.py (itself F16's fetch_f16.py); only the h44 set is new.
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

if WHICH == "h46":
    # DF46 fresh holdout: packages no earlier DF, F-audit or Dot cohort fetched (git grep of research/next and
    # audit/df-f7-f14 at freeze time), chosen and committed (FROZEN.md) before this fetch and any measurement.
    collection("H46-tz", "holdout", [("moment-timezone", v) for v in ("0.5.40", "0.5.43", "0.5.45", "0.5.46")])
    versioned("H46-ebin", "holdout", "esbuild-linux-64", "package/bin/esbuild", ("0.15.16", "0.15.17", "0.15.18"))
    collection("H46-font", "holdout", [("@fontsource/noto-sans", "5.1.0")])
    collection("H46-dfz", "holdout", [("date-fns-tz", "3.2.0")])
    put("H46-rnd", "holdout", "S", "random-6m.bin", random.Random(4646).randbytes(6 << 20))
if WHICH == "h46b":
    # DF46 second fresh holdout (after h46 failed R4 and the keep rule was revised): packages no DF, F-audit or
    # Dot cohort fetched (git grep at freeze time), committed in FROZEN.md before this fetch.
    collection("H46b-cjs", "holdout", [("core-js-compat", v) for v in ("3.34.0", "3.35.1", "3.36.1", "3.37.1", "3.38.1", "3.39.0")])
    versioned("H46b-biome", "holdout", "@biomejs/cli-linux-x64", "package/biome", ("1.9.2", "1.9.3", "1.9.4"))
    collection("H46b-roboto", "holdout", [("@fontsource/roboto", "5.1.0")])
    put("H46b-rnd", "holdout", "S", "random-6m.bin", random.Random(4647).randbytes(6 << 20))
with open(OUT / f"manifest-{WHICH}.tsv", "w") as f:
    f.write("family\tsplit\tkind\tname\tsize\tsha256\n")
    for r in rows: f.write("\t".join(map(str, r)) + "\n")
fam = {}
for r in rows: fam.setdefault((r[0], r[1]), [0, 0]); fam[(r[0], r[1])][0] += 1; fam[(r[0], r[1])][1] += r[4]
for (f, s), (n, b) in fam.items(): print(f"{f}\t{s}\t{n} objects\t{b} B")
