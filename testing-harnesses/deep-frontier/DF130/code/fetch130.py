#!/usr/bin/env python3
"""DF130 corpora (corpora.tsv, fixed before the held-out set was fetched). Newest n stable versions published before
2026-12-01 of each family: tree = the unpacked package, file = one member, archive = the published file. npm files are
checked against the registry's sha512, PyPI files against its sha256.   python3 -I fetch130.py corpora.tsv SET OUT"""
import base64, csv, fnmatch, hashlib, io, json, re, subprocess, sys, tarfile
from pathlib import Path
CUTOFF = "2026-12-01"
def curl(u):
    return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "600", u], stdout=subprocess.PIPE, check=True).stdout
def npm(pkg, _):
    doc = json.loads(curl("https://registry.npmjs.org/" + pkg.replace("/", "%2f")))
    for v in sorted((v for v in doc["versions"] if "-" not in v and doc["time"].get(v, "9") < CUTOFF), key=lambda v: doc["time"][v], reverse=True):
        d = doc["versions"][v]["dist"]; b = curl(d["tarball"])
        assert base64.b64encode(hashlib.sha512(b).digest()).decode() == d["integrity"].split()[0][7:], (pkg, v)
        yield v, ".tgz", b
def pypi(pkg, pat):
    doc = json.loads(curl(f"https://pypi.org/pypi/{pkg}/json"))
    for t, v, fs in sorted(((fs[0]["upload_time_iso_8601"], v, fs) for v, fs in doc["releases"].items() if fs and re.fullmatch(r"[0-9.]+", v)), key=lambda x: x[0], reverse=True):
        f = next((f for f in fs if fnmatch.fnmatch(f["filename"], "*" + pat)), None)
        if t < CUTOFF and f:
            b = curl(f["url"]); assert hashlib.sha256(b).hexdigest() == f["digests"]["sha256"]
            yield v, ".whl", b
out = Path(sys.argv[3])
for r in csv.DictReader(open(sys.argv[1]), delimiter="\t"):
    if r["set"] != sys.argv[2]: continue
    for i, (v, ext, b) in zip(range(int(r["n"])), {"npm": npm, "pypi": pypi}[r["source"]](r["package"], r["member"])):
        d = out / r["family"]; d.mkdir(parents=True, exist_ok=True); n = 1
        if r["form"] == "archive": (d / f"{v}{ext}").write_bytes(b); size = len(b)
        else:
            size = n = 0
            with tarfile.open(fileobj=io.BytesIO(b)) as tf:
                for m in tf:
                    if not m.isfile() or r["form"] == "file" and m.name != r["member"]: continue
                    p = (d / v / m.name if r["form"] == "tree" else d / v).resolve()
                    assert p.is_relative_to(out.resolve())
                    c = tf.extractfile(m).read(); p.parent.mkdir(parents=True, exist_ok=True); p.write_bytes(c); size += len(c); n += 1
        print(r["set"], r["family"], v, r["form"], n, size, hashlib.sha256(b).hexdigest(), sep="\t", flush=True)
