"""pyarrow over S3 against one object under both builds, interleaved: server CPU ms and wall ms per query (medians of 12 rounds, first dropped)."""
import os, sys, json, subprocess, time, statistics as S, z
for x in list(os.environ):
    if "proxy" in x.lower(): del os.environ[x]
import pyarrow.fs as fs, pyarrow.parquet as pq
f = z.WORK + "/data/ho/a/yellow_tripdata_2025-01.parquet"; arms = {"pin": 9961, "pin2": 9962, "cand": 9963}; P = {}; T = {}
for a, port in arms.items():
    st = f"{z.WORK}/stores/rd-{a}"; subprocess.run(["rm", "-rf", st]); os.makedirs(st); P[a] = z.serve(a.strip("2"), st, port); ep = f"http://127.0.0.1:{port}"; z.ok(z.signed("PUT", ep + "/lab")); z.put(ep, "lab/s", open(f, "rb").read())
Q = {"footer": None, "flag": ["store_and_fwd_flag"], "fare": ["fare_amount"], "three": ["PULocationID", "tip_amount", "extra"], "all": []}; R = {}
for r in range(13):
    for q, cols in Q.items():
        for a in sorted(arms, key=lambda a: (list(arms).index(a) + r) % 3):
            s3 = fs.S3FileSystem(access_key=z.AK, secret_key=z.SK, endpoint_override=f"127.0.0.1:{arms[a]}", scheme="http", region="us-east-1"); c = z.cpu(P[a].pid); t = time.perf_counter()
            if cols is None: h = pq.ParquetFile(s3.open_input_file("lab/s")).metadata.num_rows
            else: h = pq.read_table("lab/s", filesystem=s3, columns=cols or None).num_rows
            w = time.perf_counter() - t; time.sleep(.01)
            if r: R.setdefault((q, a), []).append(((z.cpu(P[a].pid) - c) * 1e3, w * 1e3))
for q in Q:
    m = {a: (S.median(x[0] for x in R[q, a]), S.median(x[1] for x in R[q, a])) for a in arms}
    print(f"{q:7}", " ".join(f"{a} {m[a][0]:.1f}/{m[a][1]:.1f}" for a in arms), f"| cpu new/pin {m['cand'][0]/m['pin'][0]:.2f} A/A {m['pin2'][0]/m['pin'][0]:.2f}")
for a in arms: z.stop(P[a])
print("pin opens a store of the new build: verify", z.run("pin", "verify", "-store", f"{z.WORK}/stores/rd-cand", "-deep").returncode, "| new opens the pin's:", z.run("cand", "verify", "-store", f"{z.WORK}/stores/rd-pin", "-deep").returncode)
for a in arms: subprocess.run(["rm", "-rf", f"{z.WORK}/stores/rd-{a}"])
