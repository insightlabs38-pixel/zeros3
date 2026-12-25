#!/usr/bin/env python3
"""Fetches the held-out inputs of HOLDOUT.md. usage: fetch.py DEST 1|2"""
import io, json, os, sys, tarfile, zipfile, urllib.request as u
D = sys.argv[1]
def get(url): return u.urlopen(u.Request(url, headers={"User-Agent": "storage-lab"}), timeout=60).read()
def out(data, to):
    os.makedirs(to)
    t = tarfile.open(fileobj=io.BytesIO(data))
    top = lambda m: m.name.split("/", 1)
    for m in t:
        if m.isfile() and "/" in m.name and ".." not in m.name:
            p = os.path.join(to, top(m)[1]); os.makedirs(os.path.dirname(p), exist_ok=True)
            open(p, "wb").write(t.extractfile(m).read())
def pypi(name, v):
    j = json.loads(get(f"https://pypi.org/pypi/{name}/{v}/json"))
    return get([x["url"] for x in j["urls"] if x["packagetype"] == "sdist"][0])
if sys.argv[2] == "1":
    c = pypi("tornado", "6.4.2")
    for i, v in enumerate(["8.0.0", "8.1.0", "8.1.3", "8.2.0", "8.2.3"]): out(pypi("sphinx", v), f"{D}/sphinx/{i}-{v}")
    for i, v in enumerate(["v22.10.0", "v22.11.0", "v22.12.0", "v22.13.0"]): out(get(f"https://nodejs.org/dist/{v}/node-{v}-linux-x64.tar.xz"), f"{D}/node/{i}-{v}")
    for s in ("sphinx", "node"): out(c, f"{D}/{s}/control")
else:
    c = pypi("markupsafe", "3.0.2")
    for i in range(5): out(pypi("ansible-core", f"2.18.{i}"), f"{D}/ansible/{i}")
    for i in range(4):
        j = json.loads(get(f"https://pypi.org/pypi/numpy/2.2.{i}/json"))
        w = get([x["url"] for x in j["urls"] if "cp312-cp312-manylinux" in x["filename"] and "x86_64" in x["filename"]][0])
        zipfile.ZipFile(io.BytesIO(w)).extractall(f"{D}/numpy/{i}")
    for s in ("ansible", "numpy"): out(c, f"{D}/{s}/control")
