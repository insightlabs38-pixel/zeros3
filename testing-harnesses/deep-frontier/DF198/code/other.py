#!/usr/bin/env python3
"""other.py PORT STORE: the directions not taken, on a running pin: a Delta table and an Icechunk (Zarr) repository through their own libraries.
Synthetic data; MB of new objects against MB of new store after each version."""
import sys, subprocess, numpy as np, pyarrow as pa, boto3
port, store = sys.argv[1:3]; url = f"http://127.0.0.1:{port}"
s3 = boto3.client("s3", endpoint_url=url, aws_access_key_id="lab", aws_secret_access_key="labsecret", region_name="us-east-1")
for b in ("delta", "ice"):
    s3.create_bucket(Bucket=b)
def state(b):
    n = sum(o["Size"] for p in s3.get_paginator("list_objects_v2").paginate(Bucket=b) for o in p.get("Contents", []))
    return n / 1e6, int(subprocess.run(["du", "-s", "--block-size=1000", store], capture_output=True, text=True).stdout.split()[0]) / 1e3
def step(b, name, f):
    a = state(b); f(); z = state(b); print(f"{b:6} {name:24} objects +{z[0]-a[0]:7.2f} MB   store +{z[1]-a[1]:7.2f} MB", flush=True)
rng = np.random.default_rng(198)
def rows(n, day): return pa.table({"id": np.arange(n) + day * 10**7, "day": np.full(n, day), "zone": rng.integers(0, 263, n), "fare": np.round(rng.gamma(3, 5, n), 2), "tip": np.round(rng.gamma(1, 2, n), 2)})
from deltalake import DeltaTable, write_deltalake
o = {"AWS_ENDPOINT_URL": url, "AWS_ACCESS_KEY_ID": "lab", "AWS_SECRET_ACCESS_KEY": "labsecret", "AWS_REGION": "us-east-1", "AWS_ALLOW_HTTP": "true", "aws_conditional_put": "etag"}
step("delta", "create, 2 M rows", lambda: write_deltalake("s3://delta/t", rows(2_000_000, 0), storage_options=o))
step("delta", "append 40 k rows", lambda: write_deltalake("s3://delta/t", rows(40_000, 1), mode="append", storage_options=o))
step("delta", "update one zone", lambda: DeltaTable("s3://delta/t", storage_options=o).update(updates={"tip": "tip + 1"}, predicate="zone = 7"))
step("delta", "delete one zone", lambda: DeltaTable("s3://delta/t", storage_options=o).delete("zone = 9"))
import icechunk, zarr
r = icechunk.Repository.create(icechunk.s3_storage(bucket="ice", prefix="r", endpoint_url=url, allow_http=True, force_path_style=True, region="us-east-1", access_key_id="lab", secret_access_key="labsecret"))
y, x = np.mgrid[0:720, 0:1440]; field = lambda t: (np.sin(x / 90 + t / 9) * np.cos(y / 60) * 20 + rng.normal(0, .05, x.shape)).astype("f4")
def first():
    s = r.writable_session("main"); a = zarr.create_array(s.store, name="t", shape=(24, 720, 1440), chunks=(1, 360, 720), dtype="f4")
    for t in range(24): a[t] = field(t)
    s.commit("1")
def patch():
    s = r.writable_session("main"); a = zarr.open_array(s.store, path="t"); a[3, :100, :100] = 0; s.commit("2")
def grow():
    s = r.writable_session("main"); a = zarr.open_array(s.store, path="t"); a.resize((26, 720, 1440)); a[24] = field(24); a[25] = field(25); s.commit("3")
step("ice", "create, 24 fields", first); step("ice", "patch a corner of one", patch); step("ice", "append 2 fields", grow)
