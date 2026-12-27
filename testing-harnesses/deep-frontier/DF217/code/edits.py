# Random box writes through `zeros3 array write`, against a numpy model; each generation is exported and read by zarr-python and TensorStore.
import sys, os, json, subprocess, tempfile, shutil, numpy as np, zarr, tensorstore as ts, hashlib
Z, store, tree, src = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
rng = np.random.default_rng(int(sys.argv[5]) if len(sys.argv) > 5 else 1)
model = {k.replace("__", "/"): v.copy() for k, v in np.load(src + ".npz").items()}
fills = {}
g = zarr.open_group(src, mode="r")
def walk(grp, pre=""):
    for k, v in grp.members():
        if isinstance(v, zarr.Group): walk(v, pre + k + "/")
        else: fills[pre + k] = v.fill_value
walk(g)
def run(*a, inp=None):
    r = subprocess.run([Z, "array", *a], input=inp, capture_output=True)
    if r.returncode: raise SystemExit(f"{a}: {r.stderr.decode()}")
    return r.stdout
names = [k for k in model if model[k].ndim > 0]
for step in range(int(sys.argv[6]) if len(sys.argv) > 6 else 12):
    k = names[rng.integers(len(names))]
    m = model[k]
    lo = [int(rng.integers(0, n)) for n in m.shape]; hi = [int(rng.integers(l + 1, n + 1)) for l, n in zip(lo, m.shape)]
    box = ",".join(f"{l}:{h}" for l, h in zip(lo, hi)); sl = tuple(slice(l, h) for l, h in zip(lo, hi))
    if rng.random() < 0.25:
        run("write", "-store", store, "-fill", "-box", box, tree, k)
        m[sl] = fills[k]
    else:
        v = np.asarray(rng.standard_normal(m[sl].shape) * 100).astype(m.dtype) if m.dtype.kind != "b" else rng.random(m[sl].shape) > 0.5
        if m.dtype.kind == "c": v = (rng.standard_normal(m[sl].shape) + 1j).astype(m.dtype)
        le = np.ascontiguousarray(v).astype(m.dtype.newbyteorder("<"))
        with tempfile.NamedTemporaryFile(suffix=".npy", delete=False) as f: np.save(f, le)
        run("write", "-store", store, "-npy", "-box", box, tree, k, f.name); os.unlink(f.name)
        m[sl] = v
    # elements read back through the engine
    got = np.load(__import__("io").BytesIO(run("read", "-store", store, "-npy", "-box", box, tree, k)))
    assert np.array_equal(got.view(np.uint8), np.ascontiguousarray(m[sl]).astype(m.dtype.newbyteorder("<")).view(np.uint8)), (k, box)
out = tempfile.mkdtemp(); shutil.rmtree(out)
subprocess.run([Z, "tree", "export", "-store", store, "-out", out, tree], check=True, capture_output=True)
g = zarr.open_group(out, mode="r")
bad = 0
le = lambda x: np.ascontiguousarray(np.asarray(x)).astype(np.asarray(x).dtype.newbyteorder("<")).tobytes()
for k, m in model.items():
    a = g[k][...]
    if le(a) != le(m): print("zarr-python differs", k); bad += 1
    try:
        t = ts.open({"driver": "zarr3", "kvstore": {"driver": "file", "path": os.path.join(out, k)}}).result().read().result()
        if le(t) != le(m): print("tensorstore differs", k); bad += 1
    except Exception as e:
        print("tensorstore", k, type(e).__name__, str(e)[:120])
chk = json.loads(run("check", "-store", store, "-digest", tree))
for a in chk["arrays"]:
    m = model[a["path"]]; d = hashlib.sha256(np.ascontiguousarray(m).astype(m.dtype.newbyteorder("<")).tobytes()).hexdigest()
    if d != a.get("elements_sha256"): print("digest differs", a["path"], a.get("problems")); bad += 1
print("bad", bad, "files", sum(len(fs) for _, _, fs in os.walk(out)))
shutil.rmtree(out)
