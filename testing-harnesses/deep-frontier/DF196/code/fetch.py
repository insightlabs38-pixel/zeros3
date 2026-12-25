"""fetch.py OUT pypi NAME V1 V2 ...  |  fetch.py OUT npm NAME V1 ...: unpacks each release to OUT/<nn-version>/ (regular files only)."""
import io, json, os, sys, tarfile, urllib.request
out, kind, name, versions = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4:]
get = lambda u: urllib.request.urlopen(u, timeout=60).read()
for i, v in enumerate(versions):
    if kind == "pypi":
        url = next(u["url"] for u in json.loads(get(f"https://pypi.org/pypi/{name}/{v}/json"))["urls"] if u["packagetype"] == "sdist")
    else:
        url = json.loads(get(f"https://registry.npmjs.org/{name}/{v}"))["dist"]["tarball"]
    d, n = f"{out}/{i:02d}-{v}", 0
    for m in (t := tarfile.open(fileobj=io.BytesIO(get(url)))).getmembers():
        rel = m.name.split("/", 1)[-1]
        if not m.isfile() or ".." in rel.split("/") or rel.startswith("/"):
            continue
        p = os.path.join(d, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "wb") as f:
            f.write(t.extractfile(m).read())
        n += 1
    print(d, n, "files")
