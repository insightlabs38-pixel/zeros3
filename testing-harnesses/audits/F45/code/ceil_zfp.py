#!/usr/bin/env python3
"""ceil_zfp.py ARRAY.npy: zfp reversible (lossless) size and fpzip lossless size of a 2-D array, each decoded and
compared bit for bit; ints go to zfp as int32 (zfp has no 16-bit type), fpzip takes float32/float64 only."""
import sys, json, numpy as np, zfpy, fpzip
a = np.load(sys.argv[1])
out = {}
x = a.astype(np.int32) if a.dtype.kind == "i" else a
c = zfpy.compress_numpy(np.ascontiguousarray(x))  # no tolerance/rate/precision: reversible mode
y = zfpy.decompress_numpy(c)
out["zfp_rev"] = len(c) if np.array_equal(y.view(np.uint8), np.ascontiguousarray(x).view(np.uint8)) else -1
if a.dtype.kind == "f":
    c = fpzip.compress(np.ascontiguousarray(a), precision=0, order="C")
    y = fpzip.decompress(c, order="C").reshape(a.shape)
    out["fpzip"] = len(c) if np.array_equal(y.view(np.uint8), a.view(np.uint8)) else -1
print(json.dumps(out))
