"""Do column projections and rewrites still cost bytes once a store has settled?  settled.py ARM PORT KIND"""
import sys, os, subprocess, json, time, glob, base64
import z; sys.path.insert(0, z.WORK + "/f52/code"); import pqproject as P
arm, port, kind = sys.argv[1], int(sys.argv[2]), sys.argv[3]
store = f"{z.WORK}/stores/settled-{kind}-{arm}"; subprocess.run(["rm", "-rf", store]); os.makedirs(store)
ep = f"http://127.0.0.1:{port}"; p = z.serve(arm, store, port); z.ok(z.signed("PUT", ep + "/b"))
def st(tag):
    global p; z.stop(p); s = z.stats(arm, store); d = z.du(store)
    print(json.dumps(dict(arm=arm, kind=kind, tag=tag, unique=s["scope_unique_chunk_bytes"], chunks=s["scope_unique_chunk_count"], du=d)), flush=True)
def compose(src, dst, cols):
    foot = None; b = open(src, "rb").read(); import struct
    fl = struct.unpack("<I", b[-8:-4])[0]; r, size = P.project(b[-8 - fl:-8], len(b), cols)
    req = dict(compose_version=1, bucket="b", key=dst, sources=[dict(bucket="b", key="src/" + os.path.basename(src))], size=size,
        ranges=[{"data": base64.b64encode(x[1]).decode()} if x[0] == "data" else dict(source=0, offset=x[1], length=x[2]) for x in r])
    z.ok(z.signed("POST", ep + "/_zeros3/v1/compose", json.dumps(req).encode(), {"Content-Type": "application/json"}))
if kind == "proj":
    f = z.WORK + "/data/dev/yellow_2024-04.parquet"; z.put(ep, "b/src/" + os.path.basename(f), open(f, "rb").read())
    st("source"); p = z.serve(arm, store, port)
    import pyarrow.parquet as pq
    for c in pq.ParquetFile(f).schema_arrow.names: compose(f, f"proj/{c}.parquet", [c])
else:
    d = z.WORK + "/data/" + kind; fs = [f for f in sorted(glob.glob(d + "/v*.parquet")) if "v6" not in f]
    z.put(ep, "b/k/" + os.path.basename(fs[0]), open(fs[0], "rb").read()); st("source"); p = z.serve(arm, store, port)
    for f in fs[1:]: z.put(ep, "b/k/" + os.path.basename(f), open(f, "rb").read())
st("ingested")
t = time.time(); r = z.run(arm, "authority", "optimize", "-store", store, "-profile", "mixed", "-apply"); assert r.returncode == 0, r.stderr[-800:]
r = z.run(arm, "gc", "-store", store, "-apply"); r2 = z.run(arm, "repack", "-store", store, "-apply")
print(json.dumps(dict(gc=r.returncode, gcerr=r.stderr[-200:], repack=r2.returncode, err=r2.stderr[-200:], s=round(time.time() - t, 1))))
p = z.serve(arm, store, port); st("settled")
v = z.run(arm, "verify", "-store", store, "-deep"); print("verify", v.returncode, v.stderr[-200:])
