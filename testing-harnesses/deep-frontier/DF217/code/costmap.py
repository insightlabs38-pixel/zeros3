# Cost map: versions of a sharded Zarr array kept in ZeroS3, as S3 objects written by zarr-python (the way on the pin) or as
# generations of a tree written by `zeros3 array` (the candidate). One server per run on a fresh store; loopback.
import sys, os, json, time, subprocess, tempfile, shutil, glob, socket, numpy as np, zarr, s3fs, h5py
from zarr.codecs import ZstdCodec
mode, Z, data_glob = sys.argv[1], sys.argv[2], sys.argv[3]
SH, IN = (1024, 1024), (256, 256)
frames = [np.asarray(h5py.File(p)["CMI"][...]) for p in sorted(glob.glob(data_glob))[:2]]
store = tempfile.mkdtemp(prefix="cm-", dir="/home/user/lab/bench")
env = dict(os.environ, AWS_ACCESS_KEY_ID="AKIAZEROS3EXAMPLE01", AWS_SECRET_ACCESS_KEY="zeros3exampleSecretKeyForM1TestingOnly01", AWS_REGION="us-east-1")
port = 19000 + os.getpid() % 1000
srv = subprocess.Popen([Z, "serve", "-store", store, "-addr", f"127.0.0.1:{port}"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env)
ep = f"http://127.0.0.1:{port}"
for _ in range(200):
    try: socket.create_connection(("127.0.0.1", port), 0.1).close(); break
    except OSError: time.sleep(0.05)
def cpu():
    with open(f"/proc/{srv.pid}/stat") as f: x = f.read().split(")")[1].split()
    return (int(x[11]) + int(x[12])) / os.sysconf("SC_CLK_TCK")
def unique():
    out = subprocess.run([Z, "stats", "-store", store], capture_output=True, text=True).stdout
    for l in out.splitlines():
        if l.startswith("unique reachable"): return int(l.split()[2])
    return -1
def z(*a, inp=None):
    r = subprocess.run([Z, "array", a[0], "-endpoint", ep, *a[1:]], input=inp, capture_output=True, env=env)
    if r.returncode: raise SystemExit(f"{a}: {r.stderr.decode()}")
    return r.stdout
fs = s3fs.S3FileSystem(key=env["AWS_ACCESS_KEY_ID"], secret=env["AWS_SECRET_ACCESS_KEY"], client_kwargs={"endpoint_url": ep, "region_name": "us-east-1"}, use_listings_cache=False)
rows = []
def step(name, fn):
    c0, u0, t0 = cpu(), unique(), time.perf_counter()
    extra = fn() or {}
    rows.append(dict(mode=mode, step=name, wall=round(time.perf_counter() - t0, 3), server_cpu=round(cpu() - c0, 2), stored_new=unique() - u0, **extra))
    print(json.dumps(rows[-1]), flush=True)
def npy(a):
    p = tempfile.mktemp(suffix=".npy", dir=store + "/.."); np.save(p, np.ascontiguousarray(a).astype(a.dtype.newbyteorder("<"))); return p
sparse = (slice(1000, 1100), slice(2000, 2100))
patch = np.full((100, 100), -1, np.int16)
def stride(a): return a[::2, ::2]
meta = dict(shape=frames[0].shape, dtype="int16", chunks=IN, shards=SH, compressors=ZstdCodec(level=0), fill_value=-1, dimension_names=("y", "x"))
if mode == "objects":
    fs.mkdir("zarr")
    so = dict(key=env["AWS_ACCESS_KEY_ID"], secret=env["AWS_SECRET_ACCESS_KEY"], client_kwargs={"endpoint_url": ep, "region_name": "us-east-1"})
    root = lambda: zarr.open_group(zarr.storage.FsspecStore.from_url("s3://zarr/goes", storage_options=so), mode="a", zarr_format=3)
    snap = lambda: subprocess.run([Z, "snapshot", "create", "-endpoint", ep, "zarr"], capture_output=True, env=env)
    def first():
        g = root(); a = g.create_array("0", **meta); a[...] = frames[0]; snap()
    def edit():
        g = root(); g["0"][sparse] = patch; snap()
    def dense():
        g = root(); g["0"][...] = frames[1]; snap()
    def relayout():
        g = root(); m = dict(meta, shards=(2048, 2048)); b = g.create_array("0b", **m); b[...] = g["0"][...]; snap()
    def pyramid():
        g = root(); x = g["0"][...]
        for l in (1, 2, 3):
            x = stride(x); a = g.create_array(str(l), **dict(meta, shape=x.shape), overwrite=True); a[...] = x
        snap()
    def edit_refresh():
        g = root(); g["0"][(slice(2000, 2100), slice(3000, 3100))] = patch; x = g["0"][...]
        for l in (1, 2, 3):
            x = stride(x); g[str(l)][...] = x
        snap()
    steps = [("first version", first), ("sparse 100x100", edit), ("dense next frame", dense), ("shards 1024 to 2048", relayout), ("3 levels (stride)", pyramid), ("sparse, then levels again", edit_refresh)]
else:
    tree = None
    def first():
        global tree
        m = json.loads(json.dumps({"zarr_format": 3, "node_type": "array", "shape": list(frames[0].shape), "data_type": "int16", "chunk_grid": {"name": "regular", "configuration": {"chunk_shape": list(SH)}},
            "chunk_key_encoding": {"name": "default", "configuration": {"separator": "/"}}, "fill_value": -1, "dimension_names": ["y", "x"],
            "codecs": [{"name": "sharding_indexed", "configuration": {"chunk_shape": list(IN), "codecs": [{"name": "bytes", "configuration": {"endian": "little"}}, {"name": "zstd", "configuration": {"level": 0, "checksum": False}}],
            "index_codecs": [{"name": "bytes", "configuration": {"endian": "little"}}, {"name": "crc32c"}], "index_location": "end"}}]}))
        p = store + "/../g.json"; json.dump({"zarr_format": 3, "node_type": "group", "attributes": {}}, open(p, "w"))
        tree = json.loads(z("define", "-new", "-", "", p))["tree"]
        json.dump(m, open(p, "w")); z("define", tree, "0", p)
        z("write", "-npy", tree, "0", npy(frames[0]))
    def edit(): z("write", "-npy", "-box", "1000:1100,2000:2100", tree, "0", npy(patch))
    def dense(): z("write", "-npy", tree, "0", npy(frames[1]))
    def relayout(): z("layout", "-chunks", "2048,2048", tree, "0")
    def pyramid(): z("pyramid", "-levels", "3", tree, "")
    def edit_refresh():
        z("write", "-npy", "-box", "2000:2100,3000:3100", tree, "0", npy(patch)); z("pyramid", "-levels", "3", tree, "")
    steps = [("first version", first), ("sparse 100x100", edit), ("dense next frame", dense), ("shards 1024 to 2048", relayout), ("3 levels (stride)", pyramid), ("sparse, then levels again", edit_refresh)]
for n, f in steps: step(n, f)
# First useful slice: a 256x256 box of level 0 by a new zarr-python client over S3, and the same through `array read`.
box = (slice(1280, 1536), slice(2560, 2816))
want = None
for k in range(3):
    so = dict(key=env["AWS_ACCESS_KEY_ID"], secret=env["AWS_SECRET_ACCESS_KEY"], client_kwargs={"endpoint_url": ep, "region_name": "us-east-1"}, skip_instance_cache=True)
    t0 = time.perf_counter()
    path = "zarr/goes" if mode == "objects" else f"tree-{tree}"
    a = zarr.open_array(zarr.storage.FsspecStore.from_url("s3://" + path, storage_options=so, read_only=True), path="0", mode="r")
    got = a[box]
    t1 = time.perf_counter()
    print(json.dumps(dict(mode=mode, step="first slice by zarr-python over S3", wall=round(t1 - t0, 3), sum=int(got.astype("i8").sum()))), flush=True)
if mode == "array":
    for k in range(3):
        t0 = time.perf_counter(); b = z("read", "-npy", "-box", "1280:1536,2560:2816", tree, "0"); t1 = time.perf_counter()
        print(json.dumps(dict(mode=mode, step="first slice by array read", wall=round(t1 - t0, 3))), flush=True)
srv.terminate(); srv.wait()
du = sum(os.path.getsize(os.path.join(d, f)) for d, _, fs_ in os.walk(store) for f in fs_)
print(json.dumps(dict(mode=mode, step="store on disk", bytes=du)))
shutil.rmtree(store)
