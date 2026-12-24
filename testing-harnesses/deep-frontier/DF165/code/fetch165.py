#!/usr/bin/env python3
"""DF165 corpora (corpora.tsv, fixed before any measurement): the files inside the newest final wheels of each package,
one object per file under <package>/<NN>/, 01 the oldest, plus every newest wheel whole (high entropy).
Wheels are checked against PyPI's sha256.   usage: python3 -I fetch165.py CORPORA.tsv SET OUT"""
import csv, hashlib, io, json, re, subprocess, sys, zipfile
from pathlib import Path
CUTOFF = "2026-12-01"
def curl(u): return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "600", u], stdout=subprocess.PIPE, check=True).stdout
def pick(fs):
    w = [f for f in fs if f["filename"].endswith(".whl")]
    for pat in (r"cp313-cp313-manylinux.*x86_64", r"cp312-cp312-manylinux.*x86_64", r"abi3-manylinux.*x86_64", r"none-any"):
        for f in w:
            if re.search(pat, f["filename"]): return f
corp, want, out = sys.argv[1], sys.argv[2], Path(sys.argv[3]); man = []; src = []
for row in csv.reader(open(corp), delimiter="\t"):
    if row[0] != want: continue
    pkg, n = row[1], int(row[2])
    doc = json.loads(curl(f"https://pypi.org/pypi/{pkg}/json"))
    rel = sorted(((fs[0]["upload_time_iso_8601"], v, pick(fs)) for v, fs in doc["releases"].items() if fs and re.fullmatch(r"[0-9.]+", v)), reverse=True)
    rel = [r for r in rel if r[0] < CUTOFF and r[2]][:n][::-1]
    for i, (t, v, f) in enumerate(rel, 1):
        data = curl(f["url"]); assert hashlib.sha256(data).hexdigest() == f["digests"]["sha256"]
        src.append((pkg, v, t, f["filename"], f["digests"]["sha256"], len(data)))
        items = [(m.filename, m) for m in zipfile.ZipFile(io.BytesIO(data)).infolist() if not m.is_dir() and m.file_size]
        z = zipfile.ZipFile(io.BytesIO(data))
        objs = [(f"{pkg}/{i:02d}/{name}", z.read(m)) for name, m in items if ".." not in name and not name.startswith("/")]
        if i == len(rel): objs.append((f"{pkg}/{f['filename']}", data))
        for key, b in objs:
            p = out / "files" / hashlib.sha256(b).hexdigest()
            p.parent.mkdir(parents=True, exist_ok=True); p.exists() or p.write_bytes(b)
            man.append((key, len(b), p.name))
(out / "manifest.tsv").write_text("".join(f"{k}\t{n}\t{s}\n" for k, n, s in man))
(out / "sources.tsv").write_text("".join("\t".join(map(str, s)) + "\n" for s in src))
print(want, len(man), "objects", sum(n for _, n, _ in man), "bytes")
