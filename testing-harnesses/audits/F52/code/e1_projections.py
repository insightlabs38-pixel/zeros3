"""E1: exact column projections authored by compose, pin vs candidate. For each arm: fresh store, sources
PUT whole (or multipart), then single-column, three-column and all-column projections of every file; records
compose reused_bytes, store statistics before and after, and checks every projection through pyarrow over S3
against the local source columns."""
import argparse, glob, json, os, subprocess, sys, time
sys.path.insert(0, "/home/user/work/code")
import zs
import pyarrow.parquet as pq, pyarrow.fs as pafs
ap = argparse.ArgumentParser()
ap.add_argument("--arm", required=True)          # pin | cand
ap.add_argument("--files", required=True)        # glob
ap.add_argument("--tag", required=True)
ap.add_argument("--multipart", type=int, default=0)  # part size in MiB, 0 = single PUT
ap.add_argument("--sets", default="single,three,all")
ap.add_argument("--env", default="")             # e.g. ZEROS3_INGEST_ABLATE=nopagecut
a = ap.parse_args()
binary = f"{zs.WORK}/bin/zeros3-{a.arm}"
store = f"{zs.WORK}/stores/e1-{a.tag}-{a.arm}"
subprocess.run(["rm", "-rf", store]); os.makedirs(store)
env = dict(kv.split("=", 1) for kv in a.env.split(",") if kv)
port = 9300 + (1 if a.arm == "cand" else 0)
ep = f"http://127.0.0.1:{port}"
p = zs.serve(binary, store, port, env=env)
out = {"arm": a.arm, "tag": a.tag, "env": a.env, "multipart_mib": a.multipart, "puts": [], "projections": []}
try:
    zs.mb(ep, "b")
    files = sorted(glob.glob(a.files))
    for f in files:
        data = open(f, "rb").read(); k = "b/" + os.path.basename(f)
        c0 = zs.proc_cpu(p.pid); t0 = time.perf_counter()
        if a.multipart: zs.put_multipart(ep, k, data, a.multipart << 20)
        else: zs.put(ep, k, data)
        out["puts"].append({"key": k, "bytes": len(data), "wall_s": round(time.perf_counter() - t0, 3), "server_cpu_s": round(zs.proc_cpu(p.pid) - c0, 3)})
    zs.stop(p); out["stats_sources"] = zs.stats(binary, store); out["du_sources"] = zs.du(store); p = zs.serve(binary, store, port, env=env)
    fs = pafs.S3FileSystem(access_key=zs.AK, secret_key=zs.SK, endpoint_override=f"127.0.0.1:{port}", scheme="http", region="us-east-1")
    for f in files:
        names = pq.ParquetFile(f).schema_arrow.names
        sets = []
        if "single" in a.sets: sets += [[n] for n in names]
        if "three" in a.sets: sets.append(names[1:4] if len(names) > 3 else names)
        if "all" in a.sets: sets.append(names)
        for i, cols in enumerate(sets):
            dst = f"b/proj/{os.path.basename(f)}.{i}.parquet"
            c0 = zs.proc_cpu(p.pid); t0 = time.perf_counter()
            r = subprocess.run([f"{zs.WORK}/venv/bin/python", "-I", f"{zs.WORK}/code/pqproject.py", "--endpoint", ep, "--src", "b/" + os.path.basename(f), "--dst", dst, "--columns", ",".join(cols)],
                               capture_output=True, text=True, env=zs.LABENV)
            if r.returncode: raise SystemExit(r.stderr)
            res = json.loads(r.stdout)
            got = pq.read_table(dst, filesystem=fs); want = pq.read_table(f, columns=cols)
            out["projections"].append({"src": f, "dst": dst, "ncols": len(cols), "size": res["size"], "reused_bytes": res["reused_bytes"],
                                       "sha256": res["object_sha256"], "equal": got.equals(want), "wall_s": round(time.perf_counter() - t0, 3),
                                       "server_cpu_s": round(zs.proc_cpu(p.pid) - c0, 3)})
    zs.stop(p); p = None
    out["stats_after"] = zs.stats(binary, store); out["du_after"] = zs.du(store)
finally:
    if p: zs.stop(p)
print(json.dumps(out))
