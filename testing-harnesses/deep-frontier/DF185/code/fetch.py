#!/usr/bin/env python3
"""Fetches the held-out inputs of HOLDOUT.md. usage: fetch.py DEST"""
import io, json, os, sys, tarfile, urllib.request as u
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
c = pypi("tornado", "6.4.2")
for i, v in enumerate(["8.0.0", "8.1.0", "8.1.3", "8.2.0", "8.2.3"]): out(pypi("sphinx", v), f"{D}/sphinx/{i}-{v}")
for i, v in enumerate(["v22.10.0", "v22.11.0", "v22.12.0", "v22.13.0"]): out(get(f"https://nodejs.org/dist/{v}/node-{v}-linux-x64.tar.xz"), f"{D}/node/{i}-{v}")
for s in ("sphinx", "node"): out(c, f"{D}/{s}/control")
