"""make_arrays.py SAFETENSORS OUT: a Zarr v3 hierarchy written by zarr-python, the input embedding of the model
as an array of (500, 128) chunks (zstd), and a small v2 array of token counts; OUT/arrays1."""
import sys, numpy as np, zarr
from safetensors.numpy import load_file
src, out = sys.argv[1:3]
w = load_file(src)["gpt_neox.embed_in.weight"].astype(np.float32)
g = zarr.open_group(f"{out}/arrays1", mode="w", zarr_format=3)
a = g.create_array("embed", shape=w.shape, chunks=(500, 128), dtype="float32")
a[:] = w
c = zarr.open_array(f"{out}/arrays1/counts", mode="w", zarr_format=2, shape=(4096,), chunks=(1024,), dtype="<i4")
c[:] = np.arange(4096, dtype="<i4") % 97
print(w.shape, a.nchunks)
