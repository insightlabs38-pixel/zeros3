#!/usr/bin/env python3
"""Fetch release series and lay them out as successive states of one directory: OUT/g0, g1, ...
A file whose bytes did not change between two releases keeps its time; a changed one gets a new time (as an editor or
a version control checkout leaves it). usage: prep.py OUT pypi-sdist|pypi-wheel|gomod NAME VERSION..."""
import hashlib, io, json, os, shutil, sys, tarfile, urllib.request, zipfile
out, kind, name, versions = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4:]
def get(u):
    with urllib.request.urlopen(u, timeout=120) as r: return r.read()
def files(v):
    if kind == "gomod":
        b = get(f"https://proxy.golang.org/{name}/@v/{v}.zip")
    else:
        want = "sdist" if kind == "pypi-sdist" else "bdist_wheel"
        us = [u for u in json.loads(get(f"https://pypi.org/pypi/{name}/{v}/json"))["urls"] if u["packagetype"] == want]
        if want == "bdist_wheel": us = [u for u in us if "cp312-manylinux" in u["filename"] and "x86_64" in u["filename"]]
        b = get(us[0]["url"])
        assert hashlib.sha256(b).hexdigest() == us[0]["digests"]["sha256"]
    print(name, v, len(b), hashlib.sha256(b).hexdigest())
    if b[:2] == b"PK":
        z = zipfile.ZipFile(io.BytesIO(b))
        r = {i.filename: z.read(i) for i in z.infolist() if not i.is_dir()}
    else:
        t = tarfile.open(fileobj=io.BytesIO(b))
        r = {m.name: t.extractfile(m).read() for m in t if m.isreg()}
    top = {k.split("/")[0] for k in r}
    if kind == "gomod": return {k.split("@" + v + "/", 1)[1]: d for k, d in r.items()}
    return {k.split("/", 1)[1]: d for k, d in r.items()} if len(top) == 1 else r
prev, when = {}, {}
base = 1_700_000_000
for g, v in enumerate(versions):
    cur = files(v); d = os.path.join(out, f"g{g}"); shutil.rmtree(d, ignore_errors=True)
    changed = 0
    for k, b in cur.items():
        if ".." in k.split("/") or k.startswith("/"): raise SystemExit("unsafe name " + k)
        if prev.get(k) != b: when[k] = base + 86400 * g; changed += 1
        p = os.path.join(d, k); os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "wb") as f: f.write(b)
        os.utime(p, (when[k], when[k]))
    for r, ds, _ in os.walk(d): os.utime(r, (base, base))
    print(f"  g{g}: {len(cur)} files, {sum(map(len, cur.values()))} bytes, {changed} new or changed, {len(set(prev) - set(cur))} gone")
    prev = cur
