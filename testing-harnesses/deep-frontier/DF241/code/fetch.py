#!/usr/bin/env python3
"""Fetch the lab's real histories: the last 14 sdists of pip and of setuptools from PyPI, with their upload times.

usage: python3 -I fetch.py DIR      (DIR is new and empty; it gets the archives and releases.json)
"""
import hashlib, json, os, sys, urllib.request

def releases(name, n):
    d = json.load(urllib.request.urlopen(f"https://pypi.org/pypi/{name}/json", timeout=60))
    out = []
    for v, files in d["releases"].items():
        if not all(c.isdigit() or c == "." for c in v):
            continue
        for f in files:
            if f["packagetype"] == "sdist" and f["filename"].endswith(".tar.gz"):
                out.append({"family": name, "version": v, "file": f["filename"], "url": f["url"], "size": f["size"],
                            "sha256": f["digests"]["sha256"], "uploaded": f["upload_time_iso_8601"]})
    out.sort(key=lambda r: [int(x) for x in r["version"].split(".")])
    return out[-n:]

def main():
    dest = sys.argv[1]
    os.makedirs(dest, exist_ok=True)
    rels = releases("pip", 14) + releases("setuptools", 14)
    for r in rels:
        path = os.path.join(dest, r["file"])
        if not os.path.exists(path):
            with urllib.request.urlopen(r["url"], timeout=120) as resp, open(path + ".part", "wb") as f:
                f.write(resp.read())
            os.rename(path + ".part", path)
        h = hashlib.sha256(open(path, "rb").read()).hexdigest()
        if h != r["sha256"]:
            sys.exit(f"{r['file']}: sha256 {h}, PyPI says {r['sha256']}")
        del r["url"]
    json.dump(rels, open(os.path.join(dest, "releases.json"), "w"), indent=1)
    print(len(rels), "archives,", sum(r["size"] for r in rels), "bytes")

main()
