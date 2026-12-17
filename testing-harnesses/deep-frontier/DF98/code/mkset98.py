# mkset98.py OUTDIR: DF98's held-out set c98, fixed before any tuning: library
# ranks 7-9 by size from /usr/lib/x86_64-linux-gnu (h55b used 4-6), USTAR tars
# of five Python 3.13 stdlib packages not in h55b, two 6 MiB incompressible
# objects of seed 9801. Writes OUTDIR/manifest.jsonl {key, sha, size, file}.
import hashlib, io, json, os, random, sys, tarfile
out = sys.argv[1]; os.makedirs(out, exist_ok=True); man = []
def emit(key, data):
    p = os.path.join(out, "files", key.replace("/", "__")); os.makedirs(os.path.dirname(p), exist_ok=True)
    open(p, "wb").write(data); man.append({"key": key, "sha": hashlib.sha256(data).hexdigest(), "size": len(data), "file": p})
def tar_dir(path, root):
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w", format=tarfile.USTAR_FORMAT) as t:
        for dp, dns, fns in sorted(os.walk(path)):
            dns.sort()
            for fn in sorted(fns):
                p = os.path.join(dp, fn)
                if not os.path.isfile(p) or os.path.islink(p): continue
                ti = t.gettarinfo(p, arcname=os.path.relpath(p, root)); ti.mtime, ti.uid, ti.gid, ti.uname, ti.gname = 0, 0, 0, "", ""
                with open(p, "rb") as f: t.addfile(ti, f)
    return buf.getvalue()
lib = "/usr/lib/x86_64-linux-gnu"
used = {"libavcodec.so.60.31.102", "libx265.so.199", "libicudata.so.74.2", "libasan.so.8.0.0"}
c = sorted(((os.path.getsize(os.path.join(lib, f)), f) for f in os.listdir(lib) if f.startswith("lib") and ".so." in f and f not in used
            and os.path.isfile(os.path.join(lib, f)) and not os.path.islink(os.path.join(lib, f))), reverse=True)
for _, f in c[6:9]: emit("lib/" + f, open(os.path.join(lib, f), "rb").read())
base = "/usr/lib/python3.13"
for d in ("multiprocessing", "sqlite3", "tomllib", "wsgiref", "zoneinfo"): emit("py313/" + d + ".tar", tar_dir(os.path.join(base, d), base))
rng = random.Random(9801)
for i in range(2): emit("rand/c%d" % i, rng.randbytes(6 << 20))
with open(os.path.join(out, "manifest.jsonl"), "w") as f:
    for m in man: f.write(json.dumps(m) + "\n")
print("c98", len(man), "objects", sum(m["size"] for m in man), "bytes")
