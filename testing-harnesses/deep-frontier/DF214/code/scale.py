"""scale.py ZEROS3 WORK FILES VERSIONS: a synthetic dataset of many small files; what a version costs that changes 20 of them, and the parts of a publication."""
import sys, random; from lib import *
Z, W, N, V = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4]); shutil.rmtree(W, ignore_errors=True); os.makedirs(W)
S = Server(Z, W + "/s", 19370); S.s3.create_bucket(Bucket="lake"); r = random.Random(1)
def body(i):
    b = pa.BufferOutputStream(); pq.write_table(pa.table({"id": list(range(i, i + 20)), "v": [r.random() for _ in range(20)], "s": [f"row {i} {j}" for j in range(20)]}), b, compression="snappy"); return b.getvalue().to_pybytes()
from concurrent.futures import ThreadPoolExecutor
ex = ThreadPoolExecutor(16); key = lambda i: f"x/day={i // 100:04}/f{i}.parquet"
put = lambda ids: list(ex.map(lambda i: S.s3.put_object(Bucket="lake", Key=key(i), Body=body(i)), ids))
def step(what, *a):
    c, w, t = S.cpu(), S.written(), time.perf_counter(); o = S.cmd(*a); print(json.dumps({"what": what, "files": N, "ms": round(1000 * (time.perf_counter() - t), 1), "cpu_ms": round(1000 * (S.cpu() - c)), "written": S.written() - w, "out": len(o)}), flush=True); return o
put(range(N)); ser = json.loads(step("first capture", "capture", "create", "-name", "x", "data=s3://lake/x"))["series"]
step("first publication", "dataset", "publish", ser, "s3://tables/x"); step("feed of all", "dataset", "changes", "-since", "none", ser)
for v in range(V):
    kind = ["add", "replace", "delete"][v % 3]
    ids = range(N + 20 * v, N + 20 * v + 20) if kind == "add" else r.sample(range(N), 20)
    ex.map and (list(ex.map(lambda i: S.s3.delete_object(Bucket="lake", Key=key(i)), ids)) if kind == "delete" else put(ids))
    step(kind + ": capture", "capture", "take", ser); step(kind + ": publication", "dataset", "publish", ser, "s3://tables/x"); step(kind + ": feed", "dataset", "changes", "-since", str(v + 1), ser)
S.cmd("capture", "prune", "-keep", "1", ser); put(range(20)); S.cmd("capture", "take", ser); S.cmd("capture", "prune", "-keep", "1", ser); step("publication without the base", "dataset", "publish", ser, "s3://tables/x")
step("nothing to publish", "dataset", "publish", ser, "s3://tables/x"); step("keep 2", "dataset", "publish", "-keep", "2", ser, "s3://tables/x")
c = duck(S.url); t = time.perf_counter(); n = c.execute("select count(*) from iceberg_scan('s3://tables/x') where day='0007'").fetchone(); print(json.dumps({"what": "DuckDB, one day", "ms": round(1000 * (time.perf_counter() - t), 1), "rows": n[0], "rss_mb": int([l for l in open(f"/proc/{S.p.pid}/status") if l.startswith("VmHWM")][0].split()[1]) // 1000})); S.stop()
