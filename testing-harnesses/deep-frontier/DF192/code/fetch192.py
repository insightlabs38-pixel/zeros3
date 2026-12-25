#!/usr/bin/env python3
"""Broad store: npm packages, the newest N plain releases each, unpacked. usage: python3 -I fetch192.py LIST SET N OUT
OUT/<pkg>/<NN>/<path>. Bytes are data, never run. Files above 4 MiB and links are left out."""
import hashlib, io, json, re, subprocess, sys, tarfile
from concurrent.futures import ProcessPoolExecutor
from pathlib import Path
lst, want, n, out = sys.argv[1], sys.argv[2], int(sys.argv[3]), Path(sys.argv[4])
def get(u): return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "60", u], stdout=subprocess.PIPE, check=True).stdout
def one(p):
    m = json.loads(get("https://registry.npmjs.org/" + p.replace("/", "%2f"))); rows = []
    vs = sorted((v for v in m["versions"] if re.fullmatch(r"\d+\.\d+\.\d+", v)), key=lambda v: [int(x) for x in v.split(".")])[-n:]
    for i, v in enumerate(vs, 1):
        d = m["versions"][v]["dist"]; b = get(d["tarball"]); assert hashlib.sha1(b).hexdigest() == d["shasum"]
        with tarfile.open(fileobj=io.BytesIO(b)) as tar:
            for t in tar:  # one pass over the archive
                if not t.isreg() or t.size == 0 or t.size > 4 << 20 or ".." in t.name: continue
                f = out / p.replace("/", "_").replace("@", "") / f"{i:02d}" / t.name.split("/", 1)[-1]
                f.parent.mkdir(parents=True, exist_ok=True); f.write_bytes(tar.extractfile(t).read()); rows.append(t.size)
    return p, len(vs), len(rows), sum(rows), vs[0], vs[-1]
if __name__ == "__main__":
    ps = [l.split("\t")[1].strip() for l in open(lst) if l.startswith(want + "\t")]
    with ProcessPoolExecutor(8) as ex:
        for r in ex.map(one, ps): print(*r, sep="\t", flush=True)
