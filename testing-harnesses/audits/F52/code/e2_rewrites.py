"""E2: versions written by one writer: PUT v1 then each rewrite; unique chunk bytes added by each (pin vs candidate)."""
import argparse, glob, json, os, subprocess, sys
sys.path.insert(0, "/home/user/work/code")
import zs
ap = argparse.ArgumentParser(); ap.add_argument("--arm"); ap.add_argument("--dir"); ap.add_argument("--tag"); ap.add_argument("--env", default="")
ap.add_argument("--multipart", type=int, default=0)
a = ap.parse_args()
binary = f"{zs.WORK}/bin/zeros3-{a.arm}"; store = f"{zs.WORK}/stores/e2-{a.tag}-{a.arm}"
subprocess.run(["rm", "-rf", store]); os.makedirs(store)
env = dict(kv.split("=", 1) for kv in a.env.split(",") if kv)
files = sorted(glob.glob(os.path.join(a.dir, "v*.parquet")))
out = {"arm": a.arm, "tag": a.tag, "env": a.env, "multipart_mib": a.multipart, "steps": []}
port = 9310; ep = f"http://127.0.0.1:{port}"
prev = None
p = zs.serve(binary, store, port, env=env); zs.mb(ep, "b"); zs.stop(p)
for f in files:
    p = zs.serve(binary, store, port, env=env)
    data = open(f, "rb").read()
    c0 = zs.proc_cpu(p.pid)
    if a.multipart: zs.put_multipart(ep, "b/" + os.path.basename(f), data, a.multipart << 20)
    else: zs.put(ep, "b/" + os.path.basename(f), data)
    cpu = zs.proc_cpu(p.pid) - c0
    zs.stop(p)
    st = zs.stats(binary, store)
    u = st["scope_unique_chunk_bytes"]
    out["steps"].append({"file": os.path.basename(f), "bytes": len(data), "unique_after": u, "added": u - (prev or 0),
                         "chunks_after": st["scope_unique_chunk_count"], "server_cpu_s": round(cpu, 3), "store_bytes": st["actual_store_file_bytes"]})
    prev = u
print(json.dumps(out))
