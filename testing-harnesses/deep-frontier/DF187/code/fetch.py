#!/usr/bin/env python3
"""fetch.py DIR PACKAGE:KIND:COUNT...  the last COUNT final releases of PyPI packages: KIND sdist (unpacked) or wheel (files as they are).
Writes DIR/PACKAGE/<nn>-<version>/..., checked against PyPI's SHA-256."""
import hashlib, io, json, os, re, sys, tarfile, urllib.request

out = sys.argv[1]
get = lambda u: urllib.request.urlopen(u, timeout=60).read()
for spec in sys.argv[2:]:
    name, kind, count = spec.split(":")
    rel = json.loads(get("https://pypi.org/pypi/%s/json" % name))["releases"]
    have = []
    for v, files in rel.items():
        if not re.fullmatch(r"[0-9.]+", v):
            continue
        for f in files:
            n = f["filename"]
            if kind == "sdist" and f["packagetype"] == "sdist" and n.endswith((".tar.gz", ".tgz")) or \
               kind == "wheel" and re.search(r"cp31[23]-manylinux.*x86_64\.whl$|py3-none-any\.whl$", n):
                have.append((f["upload_time_iso_8601"], v, f))
    have.sort(key=lambda x: x[0])
    last = {}
    for t, v, f in have:
        last[v] = (t, v, f)
    for i, (t, v, f) in enumerate(sorted(last.values(), key=lambda x: x[0])[-int(count):]):
        b = get(f["url"])
        assert hashlib.sha256(b).hexdigest() == f["digests"]["sha256"]
        d = os.path.join(out, name, "%02d-%s" % (i, v))
        os.makedirs(d)
        if kind == "wheel":
            open(os.path.join(d, name + ".whl"), "wb").write(b)
        else:
            tar = tarfile.open(fileobj=io.BytesIO(b))
            for m in tar:
                p = m.name.split("/", 1)
                if m.isfile() and len(p) == 2 and ".." not in p[1].split("/"):
                    q = os.path.join(d, p[1])
                    os.makedirs(os.path.dirname(q), exist_ok=True)
                    with open(q, "wb") as g:
                        g.write(tar.extractfile(m).read())
        print(name, v, len(b), t[:10], flush=True)
