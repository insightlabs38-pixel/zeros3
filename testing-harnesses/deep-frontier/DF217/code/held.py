# Held-out runs of code/HOLDOUT.md: the objects way (zarr-python over S3 on the pin) against the array way (the candidate).
import sys, os, json, time, subprocess, tempfile, shutil, glob, socket, hashlib, numpy as np, zarr, h5py
from zarr.codecs import ZstdCodec
mode, Z, which = sys.argv[1], sys.argv[2], sys.argv[3]
D = "/home/user/lab/data/held"
if which == "H1":
    full = np.load(D + "/era5_t2m_20200701.npy")
    first, rest = full[:12], full[12:]
    inner, shard, fill = (1, 181, 360), (1, 724, 1440), float("nan")
    factors, dims = (1, 2, 2), ["t", "y", "x"]
    sparse = [(h, slice(300, 340), slice(700, 740)) for h in (2, 5, 9)]
    sparse2 = (slice(7, 8), slice(100, 140), slice(1000, 1040))
else:
    frames = [np.asarray(h5py.File(p)["CMI"][...]) for p in sorted(glob.glob(D + "/*G18*.nc"))]
    first, rest = frames[0], frames[1]
    inner, shard, fill = (256, 256), (1024, 1024), -1
    factors, dims = (2, 2), ["y", "x"]
    sparse = [(slice(600, 700), slice(1200, 1300))]
    sparse2 = (slice(1000, 1100), slice(2000, 2100))
store = tempfile.mkdtemp(prefix="held-", dir="/home/user/lab/bench")
env = dict(os.environ, AWS_ACCESS_KEY_ID="AKIAZEROS3EXAMPLE01", AWS_SECRET_ACCESS_KEY="zeros3exampleSecretKeyForM1TestingOnly01", AWS_REGION="us-east-1", NO_PROXY="127.0.0.1", no_proxy="127.0.0.1")
os.environ.update({k: env[k] for k in ("AWS_ACCESS_KEY_ID","AWS_SECRET_ACCESS_KEY","AWS_REGION","NO_PROXY","no_proxy")})
port = 20000 + os.getpid() % 1000
srv = subprocess.Popen([Z, "serve", "-store", store, "-addr", f"127.0.0.1:{port}"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env)
ep = f"http://127.0.0.1:{port}"
for _ in range(200):
    try: socket.create_connection(("127.0.0.1", port), 0.1).close(); break
    except OSError: time.sleep(0.05)
so = dict(key=env["AWS_ACCESS_KEY_ID"], secret=env["AWS_SECRET_ACCESS_KEY"], client_kwargs={"endpoint_url": ep, "region_name": "us-east-1"})
def cpu():
    with open(f"/proc/{srv.pid}/stat") as f: x = f.read().split(")")[1].split()
    return (int(x[11]) + int(x[12])) / os.sysconf("SC_CLK_TCK")
def unique():
    out = subprocess.run([Z, "stats", "-store", store], capture_output=True, text=True).stdout
    for l in out.splitlines():
        if l.startswith("unique reachable"): return int(l.split()[2])
def z(*a):
    r = subprocess.run([Z, "array", a[0], "-endpoint", ep, *a[1:]], capture_output=True, env=env)
    if r.returncode: raise SystemExit(f"{a}: {r.stderr.decode()}")
    return r.stdout
def npy(a):
    p = store + ".npy"; np.save(p, np.ascontiguousarray(a).astype(a.dtype.newbyteorder("<"))); return p
def boxs(sl, shape): return ",".join(f"{s.start}:{s.stop}" if isinstance(s, slice) else f"{s}:{s+1}" for s in sl) + "".join("," + ":" for _ in range(len(shape) - len(sl)))
def mean(x):  # levels the way a user of numpy makes them: means of blocks, padded at the edge with NaN
    out = x.astype("f8")
    pads = [(0, (-n) % f) for n, f in zip(out.shape, factors)]
    out = np.pad(out, pads, constant_values=np.nan)
    sh = []
    for n, f in zip(out.shape, factors): sh += [n // f, f]
    m = np.nanmean(out.reshape(sh), axis=tuple(range(1, 2 * len(factors), 2)))
    return m.astype(x.dtype) if x.dtype.kind == "f" else np.rint(m).astype(x.dtype)
# Warm the client's codecs in both ways, so the first slice measures the store and not imports.
_w = zarr.create_array(store={}, shape=(4, 4), chunks=(2, 2), shards=(4, 4), dtype=first.dtype, compressors=ZstdCodec(level=0)); _w[...] = 1; _w[...]
import s3fs; s3fs.S3FileSystem(**so).ls("")  # and its S3 client, which the objects way has used by step 7
model = np.array(first)
models = {}
rows = []
def step(name, fn):
    c0, u0, p0, t0 = cpu(), unique(), time.process_time(), time.perf_counter()
    extra = fn() or {}
    with open(f"/proc/{srv.pid}/status") as f:
        hwm = [int(l.split()[1]) * 1024 for l in f if l.startswith("VmHWM")][0]
    rows.append(dict(set=which, mode=mode, step=name, wall=round(time.perf_counter() - t0, 3), server_cpu=round(cpu() - c0, 2), client_cpu=round(time.process_time() - p0, 2), stored_new=unique() - u0, server_peak_rss=hwm, **extra))
    print(json.dumps(rows[-1]), flush=True)
meta = dict(dtype=first.dtype, chunks=inner, shards=shard, compressors=ZstdCodec(level=0), fill_value=fill, dimension_names=dims)
tree = None
if mode == "objects":
    subprocess.run([Z, "snapshot", "-h"], capture_output=True)
    import s3fs; s3fs.S3FileSystem(**so).mkdir("zarr")
    root = lambda: zarr.open_group(zarr.storage.FsspecStore.from_url("s3://zarr/g", storage_options=so), mode="a", zarr_format=3)
    snap = lambda: subprocess.run([Z, "snapshot", "create", "-endpoint", ep, "zarr"], capture_output=True, env=env)
    def s1():
        a = root().create_array("0", shape=first.shape, **meta); a[...] = first; snap()
    def s2():
        a = root()["0"]
        for sl in sparse: a[sl] = model[sl]
        snap()
    def s3():
        a = root()["0"]
        if which == "H1": a.resize(full.shape); a[12:24] = rest
        else: a[...] = rest
        snap()
    def levels():
        g = root(); x = g["0"][...]
        for l in (1, 2, 3):
            x = mean(x); a = g.create_array(str(l), shape=x.shape, **dict(meta, dtype=x.dtype), overwrite=True); a[...] = x
        snap()
    def s6():
        g = root(); g["0"][sparse2] = model[sparse2]; x = g["0"][...]
        for l in (1, 2, 3):
            x = mean(x); g[str(l)][...] = x
        snap()
    def s4a():
        g = root(); m = dict(meta, shards=tuple(2 * s if i == 0 else s for i, s in enumerate(shard))); b = g.create_array("0b", shape=model.shape, **m); b[...] = g["0"][...]; snap()
    def s4b():
        g = root(); m = dict(meta, chunks=(24, 64, 64), shards=(24, 256, 256)); b = g.create_array("0c", shape=model.shape, **m); b[...] = g["0"][...]; snap()
    def read(arr, sl):
        a = zarr.open_array(zarr.storage.FsspecStore.from_url("s3://zarr/g", storage_options=dict(so, skip_instance_cache=True), read_only=True), path=arr, mode="r")
        return a[sl]
else:
    def s1():
        global tree
        m = {"zarr_format": 3, "node_type": "array", "shape": list(first.shape), "data_type": str(first.dtype), "chunk_grid": {"name": "regular", "configuration": {"chunk_shape": list(shard)}},
             "chunk_key_encoding": {"name": "default"}, "fill_value": "NaN" if which == "H1" else fill, "dimension_names": dims,
             "codecs": [{"name": "sharding_indexed", "configuration": {"chunk_shape": list(inner), "codecs": [{"name": "bytes", "configuration": {"endian": "little"}}, {"name": "zstd", "configuration": {"level": 0, "checksum": False}}],
                        "index_codecs": [{"name": "bytes", "configuration": {"endian": "little"}}, {"name": "crc32c"}], "index_location": "end"}}]}
        p = store + ".json"; json.dump({"zarr_format": 3, "node_type": "group", "attributes": {}}, open(p, "w"))
        tree = json.loads(z("define", "-new", "-", "", p))["tree"]
        json.dump(m, open(p, "w")); z("define", tree, "0", p); z("write", "-npy", tree, "0", npy(first))
    def s2():
        for sl in sparse: z("write", "-npy", "-box", boxs(sl, model.shape), tree, "0", npy(model[sl]))
    def s3():
        if which == "H1": z("layout", "-shape", ",".join(map(str, full.shape)), tree, "0"); z("write", "-npy", "-box", "12:24,:,:", tree, "0", npy(rest))
        else: z("write", "-npy", tree, "0", npy(rest))
    def levels(): z("pyramid", "-levels", "3", "-method", "mean", "-factors", ",".join(map(str, factors)), tree, "")
    def s6():
        z("write", "-npy", "-box", boxs(sparse2, model.shape), tree, "0", npy(model[sparse2])); levels()
    def s4a(): z("layout", "-chunks", ",".join(str(2 * s if i == 0 else s) for i, s in enumerate(shard)), tree, "0")
    def s4b(): z("layout", "-chunks", "24,256,256", "-inner", "24,64,64", tree, "0")
    def read(arr, sl):
        a = zarr.open_array(zarr.storage.FsspecStore.from_url(f"s3://tree-{tree}", storage_options=dict(so, skip_instance_cache=True), read_only=True), path="0", mode="r")
        return a[sl]
def gen():
    if tree is None: return None
    return json.loads(z("show", tree))["generation"]
def after(name):
    models[name] = (gen(), model.copy())
step("1 first version", s1); after("1")
for sl in sparse: model[sl] = model[sl] + np.asarray(0.5 if which == "H1" else 7, model.dtype)
step("2 sparse correction", s2); after("2")
model = np.array(full) if which == "H1" else np.array(rest)
if which == "H1":
    for sl in sparse: model[sl] = model[sl] + np.float32(0.5)
step("3 growth" if which == "H1" else "3 dense next scan", s3); after("3")
step("5 three levels (mean)", levels)
model[sparse2] = model[sparse2] + np.asarray(0.25 if which == "H1" else 3, model.dtype)
step("6 sparse, then levels again", s6); after("6")
slices = [(5, slice(None), slice(None)), (slice(None), 400, 900)] if which == "H1" else [(slice(1280, 1536), slice(1536, 1792))]
for k, sl in enumerate(slices):
    for r in range(3):
        t0 = time.perf_counter(); got = read("0", sl); w = time.perf_counter() - t0
        assert np.array_equal(np.asarray(got), model[sl], equal_nan=True)
        print(json.dumps(dict(set=which, mode=mode, step=f"7 first slice {k}", wall=round(w, 3))), flush=True)
step("4a other shards, same unit", s4a); after("4a")
if which == "H1":
    step("4b time-series chunks", s4b); after("4b")
    for r in range(3):
        sl = (slice(None), 400, 900)
        t0 = time.perf_counter(); got = read("0c" if mode == "objects" else "0", sl); w = time.perf_counter() - t0
        assert np.array_equal(np.asarray(got), model[sl], equal_nan=True)
        print(json.dumps(dict(set=which, mode=mode, step="7 point series after 4b", wall=round(w, 3))), flush=True)
# Expectation 5: each generation by zarr-python and TensorStore from its S3 name, and the digest.
if mode == "array":
    import tensorstore as ts
    bad = 0
    for name, (g, m) in models.items():
        a = zarr.open_array(zarr.storage.FsspecStore.from_url(f"s3://tree-{tree}-{g}", storage_options=dict(so, skip_instance_cache=True), read_only=True), path="0", mode="r")[...]
        t = ts.open({"driver": "zarr3", "kvstore": {"driver": "s3", "bucket": f"tree-{tree}-{g}", "path": "0/", "endpoint": ep, "aws_region": "us-east-1", "aws_credentials": {"type": "environment"}}}).result().read().result()
        ok = np.array_equal(a, m, equal_nan=True) and np.array_equal(np.asarray(t).view(np.uint8), np.ascontiguousarray(m).view(np.uint8))
        d = json.loads(z("check", "-digest", "-gen", str(g), tree, "0"))["arrays"][0]["elements_sha256"]
        ok = ok and d == hashlib.sha256(np.ascontiguousarray(m).astype(m.dtype.newbyteorder("<")).tobytes()).hexdigest()
        bad += not ok
        print(json.dumps(dict(set=which, mode=mode, step=f"check generation {g} (after step {name})", zarr_python_tensorstore_digest_equal=bool(ok))), flush=True)
    print(json.dumps(dict(set=which, mode=mode, step="generations read exactly", bad=bad)))
with open(f"/proc/{srv.pid}/status") as f:
    hwm = [int(l.split()[1]) * 1024 for l in f if l.startswith("VmHWM")][0]
print(json.dumps(dict(set=which, mode=mode, step="server peak RSS", bytes=hwm)))
srv.terminate(); srv.wait()
du = sum(os.path.getsize(os.path.join(d, f)) for d, _, fs_ in os.walk(store) for f in fs_)
print(json.dumps(dict(set=which, mode=mode, step="store on disk", bytes=du)))
shutil.rmtree(store)
