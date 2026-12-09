#!/usr/bin/env python3
"""F25 corpus fetcher. npm registry wire files are checked against the registry's sha512 integrity.
OUT/<family>/manifest.tsv rows: key  version_index  version  sha256  size  path   (one object history per key;
an unrelated collection uses version_index 0 for every key). usage: python3 -I fetch25.py OUT family..."""
import base64, hashlib, io, json, os, random, subprocess, sys, tarfile
from pathlib import Path
OUT = Path(sys.argv[1]); CACHE = OUT / "_wire"; CACHE.mkdir(parents=True, exist_ok=True)
def curl(url):
    return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "900", url], stdout=subprocess.PIPE, check=True).stdout
def tgz(pkg, ver):
    p = CACHE / f"{pkg.replace('/', '__')}-{ver}.tgz"
    meta = json.loads(curl(f"https://registry.npmjs.org/{pkg.replace('/', '%2f')}/{ver}"))
    integ = meta["dist"]["integrity"]; assert integ.startswith("sha512-")
    data = p.read_bytes() if p.exists() else curl(meta["dist"]["tarball"])
    assert base64.b64encode(hashlib.sha512(data).digest()).decode() == integ[7:], (pkg, ver)
    p.write_bytes(data); return data
def latest(pkg):
    return json.loads(curl(f"https://registry.npmjs.org/{pkg.replace('/', '%2f')}/latest"))["version"]
def put(d, rows, key, vi, ver, b):
    h = hashlib.sha256(b).hexdigest(); p = d / "obj" / h[:2] / h; p.parent.mkdir(parents=True, exist_ok=True)
    if not p.exists(): p.write_bytes(b)
    rows.append(f"{key}\t{vi}\t{ver}\t{h}\t{len(b)}\t{p}")
def members(data):
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as t:
        for m in sorted(t.getmembers(), key=lambda m: m.name):
            if m.isfile():
                yield (m.name.split("/", 1)[1] if "/" in m.name else m.name), t.extractfile(m).read()
# kind "files": every file of each release (minsize..16 MiB, optional prefix) is a version of its key
# kind "tgz": each release tarball is a version of one key; kind "coll": latest release of many packages, files once
FAM = {
 # ---- dev (design and tuning) ----
 "d-jquery": ("files", "jquery", ["3.%d.%d" % v for v in ((0,0),(1,0),(1,1),(2,1),(3,1),(4,0),(4,1),(5,0),(5,1),(6,0),(7,0),(7,1))], 8 << 10, "dist/"),
 "d-lodash": ("files", "lodash", ["4.17.%d" % i for i in (4, 5, 10, 11, 14, 15, 19, 20, 21)], 1 << 10, ""),
 "d-esbuild": ("files", "@esbuild/linux-x64", ["0.19.%d" % i for i in (0, 2, 4, 6, 8, 10, 12)], 1 << 20, ""),
 "d-caniuse": ("files", "caniuse-db", ["1.0.300015%d" % i for i in (60, 65, 70, 75, 80, 85, 90)], 1 << 20, ""),
 "d-momenttgz": ("tgz", "moment", ["2.%d.0" % i for i in range(20, 31)]),
 "d-coll": ("coll", ["chalk","commander","debug","ms","semver","uuid","yargs","minimist","glob","rimraf","mkdirp","inherits",
     "safe-buffer","once","wrappy","async","bluebird","request","express","body-parser","cookie","qs","mime","mime-types",
     "accepts","negotiator","depd","statuses","on-finished","finalhandler","send","serve-static","etag","fresh","range-parser",
     "vary","content-type","content-disposition","bytes","iconv-lite","raw-body","type-is","media-typer","escape-html",
     "encodeurl","parseurl","path-to-regexp","methods","merge-descriptors","utils-merge","cookie-signature","proxy-addr",
     "forwarded","ipaddr.js","setprototypeof","toidentifier","http-errors","destroy","ee-first","unpipe","array-flatten",
     "lru-cache","yallist","ansi-regex","strip-ansi","ansi-styles","color-convert","color-name","supports-color","has-flag",
     "string-width","emoji-regex","is-fullwidth-code-point","wrap-ansi","cliui","y18n","get-caller-file","require-directory",
     "escalade","yargs-parser","camelcase","decamelize","find-up","locate-path","p-locate","p-limit","path-exists","which",
     "isexe","cross-spawn","shebang-command","shebang-regex","path-key","signal-exit","graceful-fs","fs-extra","jsonfile",
     "universalify","minimatch","brace-expansion","balanced-match","concat-map"], 512),
 "d-rand": ("rand", 4 << 20, 7),
 # ---- holdout (rules frozen in HOLDOUT.md before any fetch; packages never named by an earlier audit) ----
 "h-vuesfc": ("files", "@vue/compiler-sfc", ("pick", "3.4.", 4, 8), 8 << 10, "dist/"),
 "h-vuecore": ("files", "@vue/runtime-core", ("pick", "3.3.", 1, 8), 8 << 10, "dist/"),
 "h-typebox": ("files", "@sinclair/typebox", ("pick", "0.32.", 4, 8), 4 << 10, ""),
 "h-spdx": ("tgz", "spdx-license-list", ("pick", "6.", 1, 8)),
}
def stable(v):
    return all(p.isdigit() for p in v.split("."))
def pick(pkg, rule):
    """versions of pkg starting with prefix, stable only, ascending semver; every k-th from the first; at most n
    (the last n of that sequence when the rule's prefix is a major line with more than n candidates)."""
    _, prefix, k, n = rule
    vs = [v for v in json.loads(curl(f"https://registry.npmjs.org/{pkg.replace('/', '%2f')}"))["versions"] if v.startswith(prefix) and stable(v)]
    vs.sort(key=lambda v: tuple(int(p) for p in v.split(".")))
    return vs[::k][-n:]
def run(name):
    spec = FAM[name]; d = OUT / name; d.mkdir(exist_ok=True); rows = []
    if spec[0] in ("files", "tgz") and isinstance(spec[2], tuple):
        spec = spec[:2] + (pick(spec[1], spec[2]),) + spec[3:]
        print(name, "versions", spec[2], flush=True)
    if spec[0] == "files":
        _, pkg, vers, minsize, prefix = spec
        for vi, ver in enumerate(vers):
            for n, b in members(tgz(pkg, ver)):
                if minsize <= len(b) <= (16 << 20) and n.startswith(prefix):
                    put(d, rows, f"{pkg}/{n}", vi, ver, b)
    elif spec[0] == "tgz":
        _, pkg, vers = spec
        for vi, ver in enumerate(vers):
            put(d, rows, f"{pkg}.tgz", vi, ver, tgz(pkg, ver))
    elif spec[0] == "coll":
        _, pkgs, minsize = spec
        for pkg in pkgs:
            ver = latest(pkg)
            for n, b in members(tgz(pkg, ver)):
                if minsize <= len(b) <= (16 << 20):
                    put(d, rows, f"{pkg}/{n}", 0, ver, b)
    elif spec[0] == "rand":
        _, n, seed = spec; r = random.Random(seed)
        for i in range(8):
            put(d, rows, f"rand/{i}.bin", 0, "0", r.randbytes(n // 8))
    (d / "manifest.tsv").write_text("\n".join(rows) + "\n")
    print(name, len(rows), sum(int(r.split("\t")[4]) for r in rows), flush=True)
for n in sys.argv[2:]:
    run(n)
