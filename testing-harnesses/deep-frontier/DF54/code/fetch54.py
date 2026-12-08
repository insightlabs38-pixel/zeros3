#!/usr/bin/env python3
"""DF54 holdout h54: authentic release histories from the npm registry (FROZEN.md; rule fixed before any fetch).
For each package: its stable versions (no '-') published before 2026-01-01 in publish order, walked newest first,
keeping those whose tarball holds the listed file, until 8 are kept. Every tarball is checked against the registry's
sha512 integrity. Writes OUT/<family>-<NN><ext> (NN = 01 oldest .. 08 newest; name order is release order),
OUT/wire-plotly-<NN>.tgz (the plotly.js-dist tarballs: already-compressed control) and OUT/manifest.tsv.
usage: python3 -I fetch54.py OUT"""
import base64, hashlib, io, json, subprocess, sys, tarfile
from pathlib import Path
OUT = Path(sys.argv[1]); OUT.mkdir(parents=True, exist_ok=True)
PKGS = [("pdfjs-dist", ["package/build/pdf.worker.js", "package/build/pdf.worker.mjs"]),
        ("ace-builds", ["package/src/ace.js"]),
        ("mathjs", ["package/lib/browser/math.js"]),
        ("less", ["package/dist/less.js"]),
        ("plotly.js-dist", ["package/plotly.js"])]
CUTOFF, N = "2026-01-01", 8
def curl(url):
    return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "900", url], stdout=subprocess.PIPE, check=True).stdout
rows = []
for pkg, paths in PKGS:
    doc = json.loads(curl(f"https://registry.npmjs.org/{pkg}"))
    vers = [v for v in doc["versions"] if "-" not in v and doc["time"].get(v, "9") < CUTOFF]
    vers.sort(key=lambda v: doc["time"][v])
    kept = []
    for v in reversed(vers):
        meta = doc["versions"][v]["dist"]
        data = curl(meta["tarball"])
        assert base64.b64encode(hashlib.sha512(data).digest()).decode() == meta["integrity"][7:], (pkg, v)
        with tarfile.open(fileobj=io.BytesIO(data)) as tf:
            names = set(tf.getnames())
            p = next((p for p in paths if p in names), None)
            if p is None:
                continue
            body = tf.extractfile(p).read()
        kept.append((v, p, body, data))
        if len(kept) == N:
            break
    assert len(kept) == N, (pkg, len(kept))
    fam = pkg.replace("/", "_")
    for i, (v, p, body, data) in enumerate(reversed(kept), 1):
        ext = Path(p).suffix
        f = OUT / f"{fam}-{i:02d}{ext}"
        f.write_bytes(body)
        rows.append((f.name, pkg, v, doc["time"][v], p, len(body), hashlib.sha256(body).hexdigest()))
        if pkg == "plotly.js-dist":
            w = OUT / f"wire-plotly-{i:02d}.tgz"
            w.write_bytes(data)
            rows.append((w.name, pkg, v, doc["time"][v], "tarball", len(data), hashlib.sha256(data).hexdigest()))
with open(OUT / "manifest.tsv", "w") as f:
    f.write("file\tpackage\tversion\tpublished\tpath\tbytes\tsha256\n")
    for r in rows:
        f.write("\t".join(map(str, r)) + "\n")
print(len(rows), "files")
