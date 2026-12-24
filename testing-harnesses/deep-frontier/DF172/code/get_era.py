"""ERA5 t2m, first 32 steps (huggingface.co/datasets/nmasi/era5), written by h5py as a chunked deflated HDF5 file; v2 adds a derived variable before it."""
import urllib.request, os, sys, numpy as np, numcodecs, json, h5py
from concurrent.futures import ThreadPoolExecutor
B = "https://huggingface.co/datasets/nmasi/era5/resolve/main/data/era5_26vars_2022_1.zarr/t2m/"; out = sys.argv[1]
c = numcodecs.get_codec(json.loads(urllib.request.urlopen(B + ".zarray").read())["compressor"]); a = np.empty((32, 721, 1440), "<f4")
def one(k):
    t, y, x = k; d = np.frombuffer(c.decode(urllib.request.urlopen(B + "%d.%d.%d" % k).read()), "<f4").reshape(16, 91, 360)
    s = a[t * 16:t * 16 + 16, y * 91:y * 91 + 91, x * 360:x * 360 + 360]; s[...] = d[:s.shape[0], :s.shape[1], :s.shape[2]]
with ThreadPoolExecutor(8) as ex: list(ex.map(one, [(t, y, x) for t in range(2) for y in range(8) for x in range(4)]))
def w(p, extra):  # v1 without the shuffle filter: TensorStore has none for Zarr v2
    with h5py.File(p, "w", libver="latest") as f:
        if extra: f.create_dataset("anomaly", data=a[:4] - a[:4].mean(0), chunks=(4, 91, 180), compression="gzip", shuffle=True)
        f.create_dataset("t2m", data=a, chunks=(8, 91, 180), compression="gzip", shuffle=extra, compression_opts=4)
w(out + "/v1.h5", False); w(out + "/v2.h5", True); print(a.mean(), os.path.getsize(out + "/v1.h5"), os.path.getsize(out + "/v2.h5"))
