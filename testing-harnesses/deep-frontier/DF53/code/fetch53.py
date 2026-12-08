#!/usr/bin/env python3
"""DF53 authentic version histories from the npm registry (wire files checked against the registry's sha512).
OUT/<set>/manifest.tsv: key  version_index  version  sha256  size  path. Each key is one file path of a package;
its versions are the package's releases in the listed order (an object's history).
usage: python3 -I fetch53.py OUT dev|holdout"""
import base64, hashlib, io, json, subprocess, sys, tarfile
from pathlib import Path
OUT = Path(sys.argv[1]); WHICH = sys.argv[2]
CACHE = OUT / "_wire"; CACHE.mkdir(parents=True, exist_ok=True)
SETS = {
  # dev (seen during design)
  "dev": [("lodash", ["4.17.%d" % i for i in (4, 5, 10, 11, 14, 15, 19, 20, 21)], 16 << 10),
          ("moment", ["2.%d.0" % i for i in range(20, 31)], 16 << 10),
          ("jquery", ["3.%d.%d" % v for v in ((0, 0), (1, 0), (1, 1), (2, 1), (3, 1), (4, 0), (4, 1), (5, 0), (5, 1), (6, 0), (7, 0), (7, 1))], 32 << 10)],
  # holdout (named in FROZEN.md before any fetch)
  "holdout": [("three", ["0.%d.0" % i for i in range(150, 162)], 64 << 10),  # build/ only (PREFIX)
              ("vue", ["2.6.%d" % i for i in range(5, 15)], 48 << 10),
              ("chart.js", ["3.%d.0" % i for i in range(3, 10)], 32 << 10),
              ("d3", ["7.%d.0" % i for i in range(0, 9)], 32 << 10),
              ("handlebars", ["4.%d.0" % i for i in range(1, 8)], 16 << 10)],
  # holdout2 h53b (named in FROZEN.md before any fetch; after the h53 R4 failure and revision D53-R1)
  "holdout2": [("react-dom", ["16.8.0", "16.8.6", "16.9.0", "16.10.2", "16.11.0", "16.12.0", "16.13.0", "16.13.1", "16.14.0"], 64 << 10),
               ("bootstrap", ["5.0.0", "5.0.1", "5.0.2", "5.1.0", "5.1.1", "5.1.2", "5.1.3", "5.2.0", "5.2.1", "5.2.2", "5.2.3", "5.3.0"], 32 << 10),
               ("axios", ["1.%d.0" % i for i in range(0, 8)], 16 << 10),
               ("rxjs", ["7.%d.0" % i for i in range(0, 9)], 64 << 10),
               ("markdown-it", ["12.0.0", "12.0.4", "12.1.0", "12.2.0", "12.3.0", "13.0.0", "13.0.1", "13.0.2"], 32 << 10)],
}
PREFIX = {"three": "build/", "rxjs": "dist/bundles/", "react-dom": "umd/", "bootstrap": "dist/", "axios": "dist/", "markdown-it": "dist/"}
def curl(url):
    return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "600", url], stdout=subprocess.PIPE, check=True).stdout
def tgz(pkg, ver):
    meta = json.loads(curl(f"https://registry.npmjs.org/{pkg}/{ver}"))
    integ = meta["dist"]["integrity"]; assert integ.startswith("sha512-")
    p = CACHE / f"{pkg}-{ver}.tgz"
    data = p.read_bytes() if p.exists() else curl(meta["dist"]["tarball"])
    assert base64.b64encode(hashlib.sha512(data).digest()).decode() == integ[7:], (pkg, ver)
    p.write_bytes(data); return data
d = OUT / WHICH; d.mkdir(exist_ok=True); rows = []
for pkg, vers, minsize in SETS[WHICH]:
    for vi, ver in enumerate(vers):
        with tarfile.open(fileobj=io.BytesIO(tgz(pkg, ver)), mode="r:gz") as t:
            for m in sorted(t.getmembers(), key=lambda m: m.name):
                if not m.isfile() or m.size < minsize or m.size > (16 << 20):
                    continue
                if pkg in PREFIX and not m.name.split("/", 1)[-1].startswith(PREFIX[pkg]):
                    continue
                b = t.extractfile(m).read(); h = hashlib.sha256(b).hexdigest()
                p = d / "obj" / h[:2] / h; p.parent.mkdir(parents=True, exist_ok=True)
                if not p.exists(): p.write_bytes(b)
                name = m.name.split("/", 1)[1] if "/" in m.name else m.name
                rows.append(f"{pkg}/{name}\t{vi}\t{ver}\t{h}\t{len(b)}\t{p}")
(d / "manifest.tsv").write_text("\n".join(rows) + "\n")
print(len(rows), sum(int(r.split("\t")[4]) for r in rows))
