"""Arrays by catalog: new bytes of an exact Zarr view of an HDF5/NetCDF4 file, plain or after `dataset align`, read by
TensorStore (C++) and zarr-python.  arrays.py ARM(pin: compose without cuts; cand) PORT FILE VAR [MORE_FILES]"""
import sys, os, json, subprocess, time, base64
import numpy as np, h5py, z
arm, port, f, var = sys.argv[1], int(sys.argv[2]), sys.argv[3], sys.argv[4]
store = f"{z.WORK}/stores/arr-{arm}-{port}"; subprocess.run(["rm", "-rf", store]); os.makedirs(store); ep = f"http://127.0.0.1:{port}"
from kerchunk.hdf import SingleHdf5ToZarr
k = os.path.basename(f); out = dict(arm=arm, file=k, bytes=os.path.getsize(f))
t = time.time(); refs = SingleHdf5ToZarr(open(f, "rb"), f"s3://lab/{k}", inline_threshold=300).translate(); out["catalog_s"] = round(time.time() - t, 2)
for key in refs["refs"]:  # one codec, written as the compressor: what TensorStore reads
    if key.endswith("/.zarray"):
        m = json.loads(refs["refs"][key])
        if not m["compressor"] and len(m["filters"] or []) == 1 and m["filters"][0]["id"] == "zlib": m["compressor"], m["filters"] = m["filters"][0], None; refs["refs"][key] = json.dumps(m)
cat = f"{z.WORK}/tmp-{port}.json"; json.dump(refs, open(cat, "w")); out["catalog_bytes"] = os.path.getsize(cat)
p = z.serve(arm, store, port); z.ok(z.signed("PUT", ep + "/lab")); z.put(ep, "lab/" + k, open(f, "rb").read())
def st():
    global p; z.stop(p); s = z.stats(arm, store); p = z.serve(arm, store, port); return s["scope_unique_chunk_bytes"], s["scope_unique_chunk_count"]
def ds(*a):
    t = time.time(); r = z.run("cand", "dataset", *a[:1], "-endpoint", ep, *a[1:]); assert r.returncode == 0, r.stderr
    return json.loads(r.stdout), round(time.time() - t, 2)
out["put"] = st()
if arm == "pin":
    t = time.time()
    for key, v in refs["refs"].items():
        if isinstance(v, str): z.put(ep, f"lab/view/{key}", base64.b64decode(v[7:]) if v.startswith("base64:") else v.encode())
        else: z.ok(z.signed("POST", ep + "/_zeros3/v1/compose", json.dumps(dict(compose_version=1, bucket="lab", key=f"view/{key}", sources=[dict(bucket="lab", key=k)], ranges=[dict(source=0, offset=v[1], length=v[2])])).encode(), {"Content-Type": "application/json"}))
    out["view_s"] = round(time.time() - t, 2)
else:
    r, out["align_s"] = ds("align", cat); out["aligned"] = st(); out["align_new"] = r["bytes"] - r["reused_bytes"]
    r, out["view_s"] = ds("zarr", cat, "s3://lab/view/"); out["objects"] = r["objects"]; out["view_new"] = r["bytes"] - r["reused_bytes"]; out["view_bytes"] = r["bytes"]
out["view"] = st(); assert z.get(ep, "lab/" + k) == open(f, "rb").read()
import tensorstore as ts
os.environ.update({x: z.ENV[x] for x in ("AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY")}); os.environ["NO_PROXY"] = "127.0.0.1"
for x in list(os.environ):
    if x.lower() in ("http_proxy", "https_proxy", "all_proxy"): del os.environ[x]
want = h5py.File(f)[var]; c0 = z.cpu(p.pid)
sel = tuple(slice(0, max(1, n // 3)) for n in want.shape)
try:
    t = time.time()
    a = ts.open({"driver": "zarr", "kvstore": {"driver": "s3", "bucket": "lab", "path": f"view/{var}/", "endpoint": ep, "aws_region": "us-east-1"}}, open=True).result()
    part = a[sel].read().result(); out["ts_first_ms"] = round(1000 * (time.time() - t), 1); out["ts_cpu_ms"] = round(1000 * (z.cpu(p.pid) - c0), 1)
    full = a.read().result(); out["equal"] = bool(part.tobytes() == want[sel].astype(a.dtype.numpy_dtype).tobytes() and full.tobytes() == want[...].astype(a.dtype.numpy_dtype).tobytes())
except ValueError as e: out["tensorstore"] = "refuses: " + str(e).split(": ")[3][:60]
import zarr
from zarr.storage import FsspecStore
import s3fs
fs = s3fs.S3FileSystem(key=z.AK, secret=z.SK, endpoint_url=ep, asynchronous=True)
g = zarr.open_group(FsspecStore(fs, read_only=True, path="lab/view"), mode="r", zarr_format=2); out["zarr_equal"] = bool(np.array_equal(g[var][...], want[...], equal_nan=want.dtype.kind == "f"))
z.stop(p); out["verify"] = z.run(arm, "verify", "-store", store, "-deep").returncode; print(json.dumps(out)); subprocess.run(["rm", "-rf", store, cat])
