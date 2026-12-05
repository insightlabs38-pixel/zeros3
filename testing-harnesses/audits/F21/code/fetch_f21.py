#!/usr/bin/env python3
"""F21 step 1 fetch: the tarballs of every version an arrival needs (v, natural base b, live L1 and L2), checked
against the registry's sha512 integrity, members extracted to OUT/corpus/<pkg>/<ver>/<path> (first path component
stripped). typescript: only lib/typescript.js and lib/tsc.js. Arrivals with a version the registry no longer serves
are logged and skipped. Writes OUT/raw/members.tsv (package, version, path, size, sha256) and OUT/raw/skipped.tsv.
usage: python3 -I fetch_f21.py OUT"""
import base64, csv, hashlib, io, json, os, subprocess, sys, tarfile
OUT = sys.argv[1]
WIRE = os.path.join(OUT, "wire")
SAMPLE = {"typescript": {"lib/typescript.js", "lib/tsc.js"}}

def curl(url):
    return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "900", url], stdout=subprocess.PIPE, check=True).stdout

rows = list(csv.DictReader(open(os.path.join(OUT, "raw", "arrivals.tsv")), delimiter="\t"))
docs = {p: json.load(open(os.path.join(WIRE, p + ".json"))) for p in {r["package"] for r in rows}}
need, skipped = {}, []
for r in rows:
    vs = [r[k] for k in ("version", "base", "live1", "live2")]
    miss = [v for v in vs if v not in docs[r["package"]]["versions"]]
    if miss:
        skipped.append((r["package"], r["version"], ",".join(miss)))
        continue
    need.setdefault(r["package"], set()).update(vs)
with open(os.path.join(OUT, "raw", "skipped.tsv"), "w") as f:
    f.write("package\tversion\tnot_served\n")
    for s in skipped:
        f.write("\t".join(s) + "\n")
mem = []
for p in sorted(need):
    for v in sorted(need[p]):
        dist = docs[p]["versions"][v]["dist"]
        integ = dist["integrity"]
        assert integ.startswith("sha512-"), (p, v)
        path = os.path.join(WIRE, f"{p}-{v}.tgz")
        data = open(path, "rb").read() if os.path.exists(path) else curl(dist["tarball"])
        assert base64.b64encode(hashlib.sha512(data).digest()).decode() == integ[7:], (p, v)
        if not os.path.exists(path):
            open(path, "wb").write(data)
        with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as t:
            for m in t.getmembers():
                if not m.isfile():
                    continue
                rel = m.name.split("/", 1)[1] if "/" in m.name else m.name
                if ".." in rel.split("/") or rel.startswith("/"):
                    continue
                if p in SAMPLE and rel not in SAMPLE[p]:
                    continue
                b = t.extractfile(m).read()
                dst = os.path.join(OUT, "corpus", p, v, rel)
                os.makedirs(os.path.dirname(dst), exist_ok=True)
                open(dst, "wb").write(b)
                mem.append((p, v, rel, len(b), hashlib.sha256(b).hexdigest()))
        print(p, v, flush=True)
with open(os.path.join(OUT, "raw", "members.tsv"), "w") as f:
    f.write("package\tversion\tpath\tsize\tsha256\n")
    for m in mem:
        f.write("\t".join(map(str, m)) + "\n")
print(len(mem), "members;", len(skipped), "skipped")
