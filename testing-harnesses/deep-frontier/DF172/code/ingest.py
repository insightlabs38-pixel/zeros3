"""Rewrites by one writer: new unique bytes, chunks, server CPU, bytes written.  ingest.py ARM PORT DIR PART_MIB WORKERS [TAG]"""
import sys, os, subprocess, json, glob, time
import z
arm, port, d, part, workers = sys.argv[1], int(sys.argv[2]), sys.argv[3], int(sys.argv[4]), int(sys.argv[5])
tag = f"{os.path.basename(d)}-{part}-{workers}-{arm}-{port}"
store = f"{z.WORK}/stores/ing-{tag}"; subprocess.run(["rm", "-rf", store]); os.makedirs(store); ep = f"http://127.0.0.1:{port}"
p = z.serve(arm, store, port); z.ok(z.signed("PUT", ep + "/b")); tot = 0; prev = 0; rows = []
for f in sorted(glob.glob(d + "/*.parquet")):
    data = open(f, "rb").read(); c0 = z.cpu(p.pid); t = time.time(); k = "b/" + os.path.basename(f)
    if part: z.put_multipart(ep, k, data, part << 20, workers=workers)
    else: z.put(ep, k, data)
    w = time.time() - t; c = z.cpu(p.pid) - c0
    dead = z.du(store)
    if z.get(ep, k) != data: raise SystemExit("read differs " + f)
    peak = z.rss(p.pid); z.stop(p); s = z.stats(arm, store); u = s["scope_unique_chunk_bytes"]
    rows.append(dict(f=os.path.basename(f), mb=round(len(data) / 1e6, 1), new=u - prev, chunks=s["scope_unique_chunk_count"], cpu=round(c, 2), wall=round(w, 2), rss=peak >> 20, du=dead)); prev = u
    p = z.serve(arm, store, port)
z.stop(p); v = z.run(arm, "verify", "-store", store, "-deep")
print(json.dumps(dict(tag=tag, verify=v.returncode, rows=rows))); subprocess.run(["rm", "-rf", store])
