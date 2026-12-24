"""New bytes of all one-column views (and first three, all) of a file: arm pin composes them as F52 did.  viewcost.py ARM PORT FILE"""
import sys, os, json, struct, base64, subprocess, time, z
sys.path.insert(0, z.WORK + "/f52/code"); import pqproject as P, pyarrow.parquet as pq
arm, port, f = sys.argv[1], int(sys.argv[2]), sys.argv[3]; store = f"{z.WORK}/stores/vc-{arm}-{port}"; subprocess.run(["rm", "-rf", store]); os.makedirs(store); ep = f"http://127.0.0.1:{port}"
p = z.serve(arm, store, port); z.ok(z.signed("PUT", ep + "/lab")); b = open(f, "rb").read(); z.put(ep, "lab/s", b); names = pq.ParquetFile(f).schema_arrow.names; view = 0
z.stop(p); s0 = z.stats(arm, store); p = z.serve(arm, store, port); c0 = z.cpu(p.pid); t = time.time()
for i, cols in enumerate([[c] for c in names] + [names[:3], names]):
    if arm == "pin":
        fl = struct.unpack("<I", b[-8:-4])[0]; r, size = P.project(b[-8 - fl:-8], len(b), cols); view += size
        z.ok(z.signed("POST", ep + "/_zeros3/v1/compose", json.dumps(dict(compose_version=1, bucket="lab", key=f"v{i}", sources=[dict(bucket="lab", key="s")], size=size, ranges=[{"data": base64.b64encode(x[1]).decode()} if x[0] == "data" else dict(source=0, offset=x[1], length=x[2]) for x in r])).encode(), {"Content-Type": "application/json"}))
    else:
        r = z.run(arm, "dataset", "columns", "-endpoint", ep, "-columns", ",".join(cols), "s3://lab/s", f"s3://lab/v{i}"); assert not r.returncode, r.stderr; view += json.loads(r.stdout)["bytes"]
c = z.cpu(p.pid) - c0; w = time.time() - t; z.stop(p); s1 = z.stats(arm, store)
print(json.dumps(dict(arm=arm, f=os.path.basename(f), src=len(b), src_chunks=s0["scope_unique_chunk_count"], views=len(names) + 2, view_bytes=view, new=s1["scope_unique_chunk_bytes"] - s0["scope_unique_chunk_bytes"], cpu=round(c, 2), wall=round(w, 2), verify=z.run(arm, "verify", "-store", store, "-deep").returncode))); subprocess.run(["rm", "-rf", store])
