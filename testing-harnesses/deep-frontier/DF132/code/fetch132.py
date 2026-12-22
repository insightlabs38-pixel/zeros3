#!/usr/bin/env python3
"""DF132 collections (collections.tsv, fixed before any fetch or tuning). usage: python3 -I fetch132.py TSV SET OUT
Newest n stable versions published before CUTOFF. Members matching the regex go to OUT/<family>/<version ordinal>/<path>.
npm tarballs are checked against sha512, wheels against sha256; Go module zips are recorded. Bytes are data, never run."""
import base64, csv, fnmatch, hashlib, io, json, re, subprocess, sys, tarfile, zipfile
from pathlib import Path
CUTOFF = "2026-12-01"
def curl(u): return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "600", u], stdout=subprocess.PIPE, check=True).stdout
def npmver(pkg, n):
    doc = json.loads(curl("https://registry.npmjs.org/" + pkg.replace("/", "%2f")))
    vs = [v for v in doc["versions"] if re.fullmatch(r"[0-9.]+", v) and doc["time"].get(v, "9") < CUTOFF]
    return doc, sorted(vs, key=lambda v: doc["time"][v], reverse=True)[:n]
def npmfiles(doc, v, rx):
    d = doc["versions"][v]["dist"]; data = curl(d["tarball"])
    assert base64.b64encode(hashlib.sha512(data).digest()).decode() == d["integrity"].split()[0][7:]
    with tarfile.open(fileobj=io.BytesIO(data)) as tf:
        for m in tf:
            if m.isfile() and re.search(rx, m.name): yield m.name.removeprefix("package/"), tf.extractfile(m).read()
def npm(pkg, rx, n):
    doc, vs = npmver(pkg, n)
    for v in reversed(vs): yield v, npmfiles(doc, v, rx)
def npmset(pat, rx, n):
    a, rest = pat.split("{"); mid, b = rest.split("}")
    ps = [a + m + b for m in mid.split(",")]; docs = {p: npmver(p, n + 6) for p in ps}
    common = [v for v in docs[ps[0]][1] if all(v in d[0]["versions"] for d in docs.values())][:n]
    for v in reversed(common):
        yield v, ((p.split("/")[-1] + "/" + f, b) for p in ps for f, b in npmfiles(docs[p][0], v, rx))
def pyrel(pkg, n):
    doc = json.loads(curl(f"https://pypi.org/pypi/{pkg}/json"))
    rel = sorted(((fs[0]["upload_time_iso_8601"], v, fs) for v, fs in doc["releases"].items() if fs and re.fullmatch(r"[0-9.]+", v)), reverse=True)
    return [r for r in rel if r[0] < CUTOFF][:n]
def wheels(fs, pat, raw, rx):
    for f in fs:
        if fnmatch.fnmatch(f["filename"], "*" + pat.lstrip("*")) or not raw and re.fullmatch(fnmatch.translate("*" + pat.replace("*", "STAR")).replace("STAR", ".*"), f["filename"]) or not raw and re.search(pat.split("-manylinux")[0], f["filename"]) and "manylinux" in f["filename"] and "x86_64" in f["filename"] and "cp314t" not in f["filename"] and "cp313t" not in f["filename"]:
            data = curl(f["url"]); assert hashlib.sha256(data).hexdigest() == f["digests"]["sha256"]
            if raw: yield f["filename"], data; continue
            with zipfile.ZipFile(io.BytesIO(data)) as z:
                for m in z.namelist():
                    if re.search(rx, m): yield Path(m).name, z.read(m)
def pypi(pkg, spec, n):
    rx, pat = spec.split("$|"); rx += "$"
    for t, v, fs in reversed(pyrel(pkg, n)): yield v, wheels(fs, pat, False, rx)
def pypiraw(pkg, pat, n):
    for t, v, fs in reversed(pyrel(pkg, n)): yield v, wheels(fs, pat, True, "")
def gomod(mod, rx, n):
    vs = [v for v in curl(f"https://proxy.golang.org/{mod}/@v/list").decode().split() if re.fullmatch(r"v[0-9.]+", v)]
    vs.sort(key=lambda v: [int(x) for x in v[1:].split(".")], reverse=True)
    minor = []  # newest patch of each minor
    for v in vs:
        if v.rsplit(".", 1)[0] not in [m.rsplit(".", 1)[0] for m in minor] and json.loads(curl(f"https://proxy.golang.org/{mod}/@v/{v}.info"))["Time"] < CUTOFF: minor.append(v)
        if len(minor) == n: break
    for v in reversed(minor):
        z = zipfile.ZipFile(io.BytesIO(curl(f"https://proxy.golang.org/{mod}/@v/{v}.zip"))); pre = f"{mod}@{v}"
        yield v, ((m.removeprefix(pre + "/"), z.read(m)) for m in z.namelist() if re.search(rx, m))
def main():
    table, want, out = sys.argv[1], sys.argv[2], Path(sys.argv[3]); only = sys.argv[4:]
    for r in csv.DictReader(open(table), delimiter="\t"):
        if r["set"] != want or only and r["family"] not in only: continue
        rows, tot = [], 0
        for i, (v, files) in enumerate(globals()[r["source"]](r["package"], r["members"], int(r["n"])), 1):
            for name, data in files:
                if not data: continue  # an empty file is no object content
                assert ".." not in name; f = out / r["family"] / f"{i:02d}" / name
                f.parent.mkdir(parents=True, exist_ok=True); f.write_bytes(data); tot += len(data)
                rows.append((want, r["family"], f"{i:02d}", v, name, len(data), hashlib.sha256(data).hexdigest()))
        assert rows, r["family"]
        with open(out / f"{r['family']}.manifest.tsv", "w") as f: f.writelines("\t".join(map(str, x)) + "\n" for x in rows)
        print(r["family"], len(rows), tot, sorted({x[3] for x in rows}), flush=True)
main()
