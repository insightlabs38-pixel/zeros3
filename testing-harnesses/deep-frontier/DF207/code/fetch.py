#!/usr/bin/env python3
"""fetch.py OUT [dev]: the two states of the application in HOLDOUT.md (dev: other packages), as OUT/{0,1}/{site,docs}/ and OUT/{0,1}/disk.img"""
import hashlib, io, json, os, shutil, subprocess, sys, tarfile, urllib.request, zipfile

SETS = {"held": [("site", "jupyterlab", "4.3.0", "4.4.0", "whl"), ("disk", "notebook", "7.3.0", "7.4.0", "whl"), ("docs", "jupyter-server", "2.14.0", "2.15.0", "sdist")],
        "dev": [("site", "bokeh", "3.5.0", "3.6.0", "whl"), ("disk", "sympy", "1.12", "1.13.0", "whl"), ("docs", "flask", "3.0.0", "3.1.0", "sdist")]}
out, which = sys.argv[1], "dev" if len(sys.argv) > 2 else "held"
for n in (0, 1):
    os.makedirs("%s/%d" % (out, n))
sums = []
for part, name, a, b, kind in SETS[which]:
    meta = json.load(urllib.request.urlopen("https://pypi.org/pypi/%s/json" % name))["releases"]
    for n, v in enumerate((a, b)):
        minor = v.rsplit(".", 1)[0] + "."
        have = sorted((x for x in meta if x == v or x.startswith(minor) and x[len(minor):].isdigit()), key=lambda x: (x != v, [int(y) for y in x.split(".")]))
        f = [x for x in meta[have[0]] if (x["packagetype"] == "sdist") == (kind == "sdist")][0]
        data = urllib.request.urlopen(f["url"]).read()
        assert hashlib.sha256(data).hexdigest() == f["digests"]["sha256"]
        sums.append((part, n, f["filename"], len(data), f["digests"]["sha256"]))
        d = "%s/%d/%s" % (out, n, part)
        os.mkdir(d)
        if kind == "whl":
            zipfile.ZipFile(io.BytesIO(data)).extractall(d)
        else:
            tarfile.open(fileobj=io.BytesIO(data)).extractall(d, filter="data")
            top = os.listdir(d)
            assert len(top) == 1
            for x in os.listdir(d + "/" + top[0]):
                os.rename(d + "/" + top[0] + "/" + x, d + "/" + x)
            os.rmdir(d + "/" + top[0])
        if part != "disk":
            open(d + "/RELEASE", "w").write(str(n))
            continue
        img, size = "%s/%d/disk.img" % (out, n), 256 << 20
        with open(img, "wb") as w:
            w.truncate(size)
        subprocess.check_call(["/usr/sbin/mke2fs", "-q", "-t", "ext4", "-E", "lazy_itable_init=0,hash_seed=00000000-0000-4000-8000-000000000001", "-U", "00000000-0000-4000-8000-000000000000", "-d", d, img],
                              env=dict(os.environ, E2FSPROGS_FAKE_TIME="1700000000"))
        with open(img, "r+b") as w:
            w.seek(size)
            w.write(str(n).encode().ljust(4096, b"\n"))
        shutil.rmtree(d)
for s in sums:
    print(json.dumps(s))
