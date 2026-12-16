#!/usr/bin/env python3
"""F43: exact integer predictor on authentic PCM16 (independent of the engine). usage: pcmpred.py <corpus_dir>
Order-0 (raw), order-1 (x[n]-x[n-1]) and order-2 (x[n]-2x[n-1]+x[n-2]) residuals, kept exact as int32 then
zigzag-packed to the narrowest width that holds them; sizes after zlib-9 and xz. Also the v1-v0 sample residual."""
import json, lzma, os, sys, zlib
import numpy as np
d = sys.argv[1]
w = [x for x in json.load(open(os.path.join(d, "manifest.json"))) if x["id"] == "pcm-audio"][0]
v = [np.frombuffer(open(os.path.join(d, "pcm-audio", os.path.basename(x["file"])), "rb").read(), dtype="<i2").astype(np.int64) for x in w["versions"]]
def pack(r):
    z = np.where(r >= 0, 2 * r, -2 * r - 1)
    dt = "<u2" if z.max() < 1 << 16 else "<u4"
    b = z.astype(dt).tobytes()
    return len(zlib.compress(b, 9)), len(lzma.compress(b)), dt
x = v[0]
for name, r in (("raw", x), ("ord1", np.diff(x, prepend=0)), ("ord2", np.diff(x, n=2, prepend=[0, 0]))):
    zr, xr, dt = pack(r)
    # exactness: reconstruct
    rec = {"raw": r, "ord1": np.cumsum(r), "ord2": np.cumsum(np.cumsum(r))}[name]
    assert np.array_equal(rec, x)
    print(f"PCM\tv0\t{name}\tbytes={x.size*2}\tdeflate={zr}\txz={xr}\twidth={dt}")
dv = v[1] - v[0]
zr, xr, dt = pack(dv)
print(f"PCM\tv1-v0\tsample-residual\tchanged={int((dv!=0).sum())}\tdeflate={zr}\txz={xr}\twidth={dt}")
