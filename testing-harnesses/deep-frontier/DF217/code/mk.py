import sys, numpy as np, zarr, json, hashlib
from zarr.codecs import BytesCodec, GzipCodec, ZstdCodec, Crc32cCodec, TransposeCodec, ShardingCodec
out = sys.argv[1]
rng = np.random.default_rng(217)
root = zarr.open_group(out, mode="w", zarr_format=3)
specs = {}
def add(name, data, **kw):
    a = root.create_array(name, shape=data.shape, dtype=data.dtype, **kw)
    a[...] = data
    specs[name] = data
f = rng.standard_normal((70, 45)).astype("f4"); f[3,4] = np.nan; f[5,5] = -0.0
f.view("u4")[7,7] = 0x7fc00123  # a NaN with a payload
add("plain", f, chunks=(16, 10), compressors=ZstdCodec(level=3, checksum=True))
add("gz", rng.integers(-5, 5, (33, 17, 5)).astype(">i8"), chunks=(8, 8, 5), compressors=GzipCodec(level=5), fill_value=-3)
add("sharded", rng.integers(0, 1000, (100, 64)).astype("u2"), chunks=(10, 8), shards=(50, 32), compressors=ZstdCodec(level=0))
h = np.zeros((40, 40), "f2"); h[10:20, 5:9] = rng.standard_normal((10, 4)).astype("f2")
add("half", h, chunks=(8, 8), fill_value=0)
add("bools", rng.random((25,)) > 0.5, chunks=(7,))
add("cplx", (rng.standard_normal((12, 12)) + 1j*rng.standard_normal((12,12))).astype("c8"), chunks=(5, 5))
g = root.create_group("grp")
a = g.create_array("t", shape=(9, 11, 13), dtype="f8", chunks=(4, 4, 4), filters=[TransposeCodec(order=(2, 0, 1))], serializer=BytesCodec(endian="big"), compressors=[GzipCodec(level=1), Crc32cCodec()])
a[...] = rng.standard_normal((9, 11, 13)); specs["grp/t"] = a[...]
z = root.create_array("scalar", shape=(), dtype="i4", fill_value=7); z[...] = 42; specs["scalar"] = np.asarray(z[...])
e = root.create_array("empty", shape=(30, 30), dtype="f4", chunks=(10, 10), fill_value="NaN"); specs["empty"] = e[...]
np.savez(out + ".npz", **{k.replace("/", "__"): v for k, v in specs.items()})
for k, v in specs.items():
    le = np.ascontiguousarray(v).astype(v.dtype.newbyteorder("<"))
    print(k, hashlib.sha256(le.tobytes()).hexdigest())
