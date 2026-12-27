#!/usr/bin/env python3
"""Independent check of a DF238 output: Python's tarfile, zipfile and gzip read each archive; the exported directory must hold
exactly what they read: every path, its type, the SHA-256 of every file, link targets, file modes and file times (seconds).
usage: check.py SPEC.json DIR   (SPEC: output directory -> archive file)"""
import gzip, hashlib, io, json, os, stat, sys, tarfile, zipfile

spec, root = json.load(open(sys.argv[1])), sys.argv[2]
want = {}
def add(base, name, kind, data=None, mode=None, mtime=None, link=None):
    parts = [p for p in name.strip("/").split("/") if p not in ("", ".")]
    full = "/".join([base] + parts)
    d = full
    while "/" in d:
        d = d.rsplit("/", 1)[0]
        want.setdefault(d, ("dir",))
    if kind == "dir":
        want[full] = ("dir",)
    elif kind == "link":
        want[full] = ("link", link)
    elif kind == "hard":
        want[full] = ("hard", "/".join([base] + [p for p in link.strip("/").split("/") if p not in ("", ".")]))
    else:
        want[full] = ("file", hashlib.sha256(data).hexdigest(), mode & 0o7777, int(mtime))
for base, path in spec.items():
    raw = open(path, "rb").read()
    want.setdefault(base, ("dir",))
    if raw[:2] == b"PK":
        z = zipfile.ZipFile(io.BytesIO(raw))
        for i in z.infolist():
            if i.is_dir():
                add(base, i.filename, "dir")
            else:
                import calendar
                t = calendar.timegm(i.date_time + (0, 0, -1))
                mode = (i.external_attr >> 16) & 0o7777 if i.create_system == 3 else 0o666
                add(base, i.filename, "file", z.read(i), mode or 0o644, t)
    else:
        t = tarfile.open(fileobj=io.BytesIO(raw))
        for m in t.getmembers():
            if m.isdir():
                add(base, m.name, "dir")
            elif m.issym():
                add(base, m.name, "link", link=m.linkname)
            elif m.islnk():
                add(base, m.name, "hard", link=m.linkname)
            elif m.isfile():
                add(base, m.name, "file", t.extractfile(m).read(), m.mode, m.mtime)
got = {}
for d, ds, fs in os.walk(root):
    for n in ds + fs:
        p = os.path.join(d, n)
        rel = os.path.relpath(p, root).replace(os.sep, "/")
        st = os.lstat(p)
        if stat.S_ISLNK(st.st_mode):
            got[rel] = ("link", os.readlink(p))
        elif stat.S_ISDIR(st.st_mode):
            got[rel] = ("dir",)
        else:
            got[rel] = ("file", hashlib.sha256(open(p, "rb").read()).hexdigest(), stat.S_IMODE(st.st_mode), int(st.st_mtime), st.st_ino)
inos = {}
for rel, g in got.items():
    if g[0] == "file":
        inos.setdefault(g[4], []).append(rel)
bad = []
for rel, w in want.items():
    g = got.get(rel)
    if w[0] == "hard":
        if g is None or g[0] != "file" or rel not in inos.get(g[4], []) or w[1] not in inos.get(g[4], []):
            bad.append(f"{rel}: not a hard link to {w[1]}")
    elif g is None:
        bad.append(f"{rel}: missing")
    elif g[0] == "file" and w[0] == "file":
        if g[1:4] != w[1:4]:
            bad.append(f"{rel}: {g[1:4]} want {w[1:4]}")
    elif g != w:
        bad.append(f"{rel}: {g} want {w}")
extra = [r for r in got if r not in want]
files = sum(1 for w in want.values() if w[0] != "dir")
print(json.dumps({"paths": len(want), "files": files, "differences": len(bad) + len(extra), "first": (bad + [x + ": extra" for x in extra])[:5]}))
sys.exit(1 if bad or extra else 0)
