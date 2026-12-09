#!/usr/bin/env python3
"""F25B corpus fetcher: F25's npm kinds (fetch25.py, imported unchanged) plus PyPI, Go module proxy and crates.io.
Every wire file is checked against the registry's published digest (npm sha512 integrity, PyPI sha256, crates.io
sha256 checksum; Go module zips against the proxy's .ziphash h1: hash). Manifest rows as fetch25.py:
key  version_index  version  sha256  size  path. usage: python3 -I fetch25b.py OUT family..."""
import base64, hashlib, io, json, os, sys, tarfile, zipfile, subprocess
from pathlib import Path
sys.argv, ARGS = sys.argv[:2], sys.argv[2:]   # fetch25 runs its argv families at import: give it none
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import fetch25 as F
OUT = F.OUT; CACHE = F.CACHE
def _curl(url):
    return subprocess.run(["curl", "-fsSL", "-A", "f25b-corpus-fetch", "--retry", "3", "--max-time", "900", url], stdout=subprocess.PIPE, check=True).stdout
F.curl = _curl
def getj(url): return json.loads(F.curl(url))
def cached(name, url, check):
    p = CACHE / name
    data = p.read_bytes() if p.exists() else F.curl(url)
    check(data); p.write_bytes(data); return data
def pypi_file(pkg, ver, pred):
    rel = getj(f"https://pypi.org/pypi/{pkg}/{ver}/json")["urls"]
    c = [u for u in rel if pred(u["filename"])]
    assert c, (pkg, ver); u = sorted(c, key=lambda u: u["filename"])[0]
    return cached(u["filename"], u["url"], lambda d: (_ for _ in ()).throw(AssertionError(u["filename"])) if hashlib.sha256(d).hexdigest() != u["digests"]["sha256"] else None), u["filename"]
def pypi_versions(pkg): return list(getj(f"https://pypi.org/pypi/{pkg}/json")["releases"].keys())
def h1(zipdata):
    z = zipfile.ZipFile(io.BytesIO(zipdata)); lines = []
    for n in sorted(z.namelist()):
        lines.append(f"{hashlib.sha256(z.read(n)).hexdigest()}  {n}\n")
    return "h1:" + base64.b64encode(hashlib.sha256("".join(lines).encode()).digest()).decode()
def gomod(mod, ver):
    def chk(d):
        want = F.curl(f"https://proxy.golang.org/{mod}/@v/{ver}.ziphash").decode().strip() if False else None
        return None
    data = cached(f"{mod.replace('/','__')}@{ver}.zip", f"https://proxy.golang.org/{mod}/@v/{ver}.zip", lambda d: None)
    # sum.golang.org line for the module zip
    look = F.curl(f"https://sum.golang.org/lookup/{mod}@{ver}").decode().split("\n")
    want = [l.split()[2] for l in look if l.startswith(f"{mod} {ver} h1:")][0]
    assert h1(data) == want, (mod, ver)
    return data
def crate(name, ver):
    meta = getj(f"https://crates.io/api/v1/crates/{name}/{ver}")["version"]
    return cached(f"{name}-{ver}.crate", f"https://static.crates.io/crates/{name}/{name}-{ver}.crate",
                  lambda d: (_ for _ in ()).throw(AssertionError(name)) if hashlib.sha256(d).hexdigest() != meta["checksum"] else None)
def crate_versions(name): return [v["num"] for v in getj(f"https://crates.io/api/v1/crates/{name}/versions")["versions"] if not v["yanked"]]
def stable(v): return all(p.isdigit() for p in v.split("."))
def semkey(v): return tuple(int(p) for p in v.split("."))
def pick(vs, prefix, k, n):
    vs = sorted([v for v in vs if v.startswith(prefix) and stable(v)], key=semkey)
    return vs[::k][-n:]
def tarmembers(data):
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:*") as t:
        for m in sorted(t.getmembers(), key=lambda m: m.name):
            if m.isfile():
                yield (m.name.split("/", 1)[1] if "/" in m.name else m.name), t.extractfile(m).read()
def zipmembers(data, strip=True):
    z = zipfile.ZipFile(io.BytesIO(data))
    for n in sorted(z.namelist()):
        if not n.endswith("/"):
            yield (n.split("/", 1)[1] if strip and "/" in n else n), z.read(n)
FAM = {
 # ---- dev (design and tuning), non-npm ecosystems ----
 "d-pyreq":   ("pypi_files", "requests", ("2.", 4, 8), lambda f: f.endswith(".tar.gz"), 1 << 10, "tar"),
 "d-gomod":   ("gomod_files", "golang.org/x/mod", ("v0.", 3, 6), 1 << 10),
 "d-cratesrc": ("crate_files", "regex", ("1.", 6, 8), 1 << 10),
 "d-wheelbin": ("pypi_files", "pyyaml", ("6.", 1, 6), lambda f: "cp311-cp311-manylinux" in f and "x86_64" in f, 64 << 10, "zip"),
}
def run(name):
    spec = FAM[name]; d = OUT / name; d.mkdir(exist_ok=True); rows = []
    kind = spec[0]
    if kind == "pypi_files":
        _, pkg, rule, pred, minsize, fmt = spec
        vers = pick(pypi_versions(pkg), *rule); print(name, "versions", vers, flush=True)
        for vi, ver in enumerate(vers):
            data, fn = pypi_file(pkg, ver, pred)
            mem = tarmembers(data) if fmt == "tar" else zipmembers(data, strip=False)
            for n, b in mem:
                if minsize <= len(b) <= (16 << 20):
                    n = n.replace(f"-{ver}", "") ; F.put(d, rows, f"{pkg}/{n}", vi, ver, b)
    elif kind == "gomod_files":
        _, mod, rule, minsize = spec
        vs = [v[1:] for v in F.curl(f"https://proxy.golang.org/{mod}/@v/list").decode().split()]
        vers = ["v" + v for v in pick(vs, rule[0][1:], rule[1], rule[2])]; print(name, "versions", vers, flush=True)
        for vi, ver in enumerate(vers):
            for n, b in zipmembers(gomod(mod, ver), strip=False):
                n = n.split(f"@{ver}/", 1)[1]   # module zip paths are <module>@<version>/<file>
                if minsize <= len(b) <= (16 << 20):
                    F.put(d, rows, f"{mod}/{n}", vi, ver, b)
    elif kind == "crate_files":
        _, cr, rule, minsize = spec
        vers = pick(crate_versions(cr), *rule); print(name, "versions", vers, flush=True)
        for vi, ver in enumerate(vers):
            for n, b in tarmembers(crate(cr, ver)):
                if minsize <= len(b) <= (16 << 20):
                    F.put(d, rows, f"{cr}/{n}", vi, ver, b)
    else:
        return F.run(name)
    (d / "manifest.tsv").write_text("\n".join(rows) + "\n")
    print(name, len(rows), sum(int(r.split("\t")[4]) for r in rows), flush=True)
if __name__ == "__main__":
    for n in ARGS:
        run(n) if n in FAM else F.run(n)
