#!/usr/bin/env python3
"""Fetches the held-out inputs of HOLDOUT.md. usage: fetch.py DEST 1|2|3"""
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
    ctl, text, tv, wheel, wv = {
        "2": (("markupsafe", "3.0.2"), "ansible-core", [f"2.18.{i}" for i in range(5)], "numpy", [f"2.2.{i}" for i in range(4)]),
        "3": (("click", "8.1.8"), "mkdocs-material", ["9.6.0", "9.6.5", "9.6.10", "9.6.14"], "scipy", [f"1.15.{i}" for i in range(4)]),
    }[sys.argv[2]]
    for i, v in enumerate(tv): out(pypi(text, v), f"{D}/{text}/{i}")
    for i, v in enumerate(wv):
        j = json.loads(get(f"https://pypi.org/pypi/{wheel}/{v}/json"))
        w = get([x["url"] for x in j["urls"] if "cp312-cp312-manylinux" in x["filename"] and "x86_64" in x["filename"]][0])
        zipfile.ZipFile(io.BytesIO(w)).extractall(f"{D}/{wheel}/{i}")
    for s in (text, wheel): out(pypi(*ctl), f"{D}/{s}/control")
