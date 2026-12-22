#!/usr/bin/env python3
"""DF127 corpora (corpora.tsv, fixed before any fetch or measurement): DF125 fetch125.py with a count per family
and Hugging Face revisions (member FILE@rev,rev; inert safetensors only).
For each family: stable versions (no '-', final PEP 440 releases) published before CUTOFF, newest first, keeping
those that hold the listed member, until n are kept; 01 is the oldest. npm tarballs are checked against the
registry's sha512, PyPI files against its sha256, Go module zips are recorded from proxy.golang.org.
Writes OUT/<kind>/<family>/<NN>[ext] and OUT/manifest.tsv.   usage: python3 -I fetch127.py CORPORA.tsv SET OUT"""
import base64, csv, fnmatch, hashlib, io, json, re, subprocess, sys, tarfile
from pathlib import Path
CUTOFF = "2026-12-01"
def curl(url):
    return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "600", url], stdout=subprocess.PIPE, check=True).stdout
def npm(pkg, member):
    doc = json.loads(curl("https://registry.npmjs.org/" + pkg.replace("/", "%2f")))
    vs = [v for v in doc["versions"] if "-" not in v and doc["time"].get(v, "9") < CUTOFF]
    for v in sorted(vs, key=lambda v: doc["time"][v], reverse=True):
        d = doc["versions"][v]["dist"]
        data = curl(d["tarball"])
        assert base64.b64encode(hashlib.sha512(data).digest()).decode() == d["integrity"].split()[0][7:], (pkg, v)
        if member == "*":
            yield v, doc["time"][v], ".tgz", data
            continue
        with tarfile.open(fileobj=io.BytesIO(data)) as tf:
            if member in tf.getnames():
                yield v, doc["time"][v], Path(member).suffix, tf.extractfile(member).read()
def pypi(pkg, pat):
    doc = json.loads(curl(f"https://pypi.org/pypi/{pkg}/json"))
    rel = [(fs[0]["upload_time_iso_8601"], v, fs) for v, fs in doc["releases"].items() if fs and re.fullmatch(r"[0-9.]+", v)]
    for t, v, fs in sorted(rel, reverse=True):
        f = next((f for f in fs if fnmatch.fnmatch(f["filename"], "*" + pat)), None)
        if t < CUTOFF and f:
            data = curl(f["url"])
            assert hashlib.sha256(data).hexdigest() == f["digests"]["sha256"], (pkg, v)
            yield v, t, ".whl", data
def gomod(mod, _):
    vs = [v for v in curl(f"https://proxy.golang.org/{mod}/@v/list").decode().split() if re.fullmatch(r"v0\.[0-9.]+", v)]
    for v in sorted(vs, key=lambda v: [int(x) for x in v[1:].split(".")], reverse=True):
        t = json.loads(curl(f"https://proxy.golang.org/{mod}/@v/{v}.info"))["Time"]
        if t < CUTOFF:
            yield v, t, ".zip", curl(f"https://proxy.golang.org/{mod}/@v/{v}.zip")
def hf(repo, spec):
    name, revs = spec.split("@")
    for r in reversed(revs.split(",")):
        yield r, "", ".st", curl(f"https://huggingface.co/{repo}/resolve/{r}/{name}")
def main():
    table, want, out = sys.argv[1], sys.argv[2], Path(sys.argv[3])
    rows = []
    for r in csv.DictReader(open(table), delimiter="\t"):
        if r["set"] != want:
            continue
        kept, N = [], int(r["n"])
        for item in {"npm": npm, "pypi": pypi, "gomod": gomod, "hf": hf}[r["source"]](r["package"], r["member"]):
            kept.append(item)
            if len(kept) == N:
                break
        assert len(kept) == N, (r["family"], len(kept))
        d = out / r["kind"] / r["family"]
        d.mkdir(parents=True, exist_ok=True)
        for i, (v, t, ext, data) in enumerate(reversed(kept), 1):
            f = d / f"{i:02d}{ext}"
            f.write_bytes(data)
            rows.append((want, r["family"], f.name, r["package"], v, t[:10], len(data), hashlib.sha256(data).hexdigest()))
        print(r["family"], len(kept), sum(len(k[3]) for k in kept), flush=True)
    with open(out / "manifest.tsv", "w") as f:
        f.write("set\tfamily\tfile\tpackage\tversion\tpublished\tbytes\tsha256\n")
        f.writelines("\t".join(map(str, r)) + "\n" for r in rows)
main()
