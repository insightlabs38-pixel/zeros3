import sys, numpy as np, zarr, subprocess, tempfile, shutil, json
Z, store, tree, method = sys.argv[1:5]
out = tempfile.mkdtemp(); shutil.rmtree(out)
subprocess.run([Z, "tree", "export", "-store", store, "-out", out, tree], check=True, capture_output=True)
g = zarr.open_group(out + "/img", mode="r")
ms = g.attrs["ome"]["multiscales"][0]
lv = [np.asarray(g[d["path"]][...]) for d in ms["datasets"]]
def down(a, f=2):
    if method == "stride": return a[::f, ::f]
    h, w = -(-a.shape[0] // f), -(-a.shape[1] // f)
    o = np.empty((h, w), a.dtype)
    for i in range(h):
        for j in range(w):
            b = a[i*f:(i+1)*f, j*f:(j+1)*f]
            if a.dtype.kind == "f": o[i, j] = (b.astype("f8").sum() / b.size).astype(a.dtype)
            else:
                s, n = int(b.astype(object).sum()), b.size
                q, r = divmod(s, n)
                if 2*r > n or 2*r == n and q % 2: q += 1
                o[i, j] = q
    return o
bad = 0
for k in range(1, len(lv)):
    want = down(lv[k-1])
    if want.shape != lv[k].shape or not np.array_equal(want, lv[k]): bad += 1; print("level", k, "differs", want.shape, lv[k].shape)
print("levels", [l.shape for l in lv], "bad", bad, "scale", [d["coordinateTransformations"][0]["scale"] for d in ms["datasets"]], ms["metadata"]["zeros3"])
shutil.rmtree(out)
