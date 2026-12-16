#!/usr/bin/env python3
"""gen_variants.py SRC_DIR OUT_DIR: labelled writer and layout variants of the dev VIIRS days, written with
trusted lab writers (netCDF4-python / h5py / zarr-python, HDF5 plugins disabled). Values are the stored
integer fields of each day (sst int16 counts, qual_sst uint8), so every variant holds the same information
in a different container encoding. Families (each a directory of days or snapshots):
  v-l1      netCDF4, deflate 1 + shuffle, chunks 512x512            (deflate_fast path)
  v-l6ns    netCDF4, deflate 6, no shuffle, chunks 256x1024
  v-l9f     netCDF4, float32 physical sst (NaN fill, signed zeros), deflate 9 + shuffle, chunks 360x720
  v-contig  netCDF4, no filter, contiguous                          (no units: must not regress)
  v-mixed   HDF5 (h5py): deflate 4 + fletcher32, LZF (unsupported filter), uncompressed chunked
  v-append  netCDF4 with unlimited time, day k holds days 1..k (one key, append history)
  v-z2zlib  Zarr v2 directory store, numcodecs Zlib(5), chunks 540x1080 (one snapshot per day)
  v-z3gz    Zarr v3, sharding 1080x2160 with inner 270x540 chunks, bytes + gzip(5) (one snapshot per day)
  v-rand    HDF5 float32 uniform random 2048x2048, deflate 4 + shuffle (high-entropy control, stored blocks)"""
import os, sys
os.environ["HDF5_PLUGIN_PATH"] = "/nonexistent"
import numpy as np, h5py, netCDF4, zarr
from zarr.codecs import BytesCodec, GzipCodec, ShardingCodec

src, out = sys.argv[1], sys.argv[2]
days = sorted(f for f in os.listdir(src) if f.endswith(".nc"))
def load(p):
    with h5py.File(p, "r") as f:
        return f["sst"][...], f["qual_sst"][...], float(f["sst"].attrs["scale_factor"][0]), float(f["sst"].attrs["add_offset"][0])
def mk(d):
    os.makedirs(os.path.join(out, d), exist_ok=True)
    return os.path.join(out, d)

def nc(path, sst, qual, *, level, shuffle, chunks, contiguous=False, float32=None):
    with netCDF4.Dataset(path, "w", format="NETCDF4") as ds:
        ds.createDimension("lat", sst.shape[0]); ds.createDimension("lon", sst.shape[1])
        kw = dict(contiguous=True) if contiguous else dict(zlib=True, complevel=level, shuffle=shuffle, chunksizes=chunks)
        if float32 is not None:
            v = ds.createVariable("sst", "f4", ("lat", "lon"), fill_value=np.float32(np.nan), **kw)
            v.set_auto_maskandscale(False); v[:] = float32
        else:
            v = ds.createVariable("sst", "i2", ("lat", "lon"), fill_value=np.int16(-32767), **kw)
            v.set_auto_maskandscale(False); v[:] = sst
        q = ds.createVariable("qual_sst", "u1", ("lat", "lon"), **kw)
        q.set_auto_maskandscale(False); q[:] = qual
        ds.history = "F45 lab variant"

hist = []
for i, dname in enumerate(days):
    sst, qual, sf, ao = load(os.path.join(src, dname))
    tag = "d%d" % i
    nc(os.path.join(mk("v-l1"), tag + ".nc"), sst, qual, level=1, shuffle=True, chunks=(512, 512))
    nc(os.path.join(mk("v-l6ns"), tag + ".nc"), sst, qual, level=6, shuffle=False, chunks=(256, 1024))
    f32 = np.where(sst == -32767, np.float32(np.nan), sst.astype(np.float32) * np.float32(sf) + np.float32(ao)).astype(np.float32)
    f32[0, :8] = np.float32(-0.0)  # signed zeros must survive
    nc(os.path.join(mk("v-l9f"), tag + ".nc"), sst, qual, level=9, shuffle=True, chunks=(360, 720), float32=f32)
    nc(os.path.join(mk("v-contig"), tag + ".nc"), sst, qual, level=0, shuffle=False, chunks=None, contiguous=True)
    with h5py.File(os.path.join(mk("v-mixed"), tag + ".h5"), "w", libver="latest") as f:
        f.create_dataset("sst_deflate_f32", data=sst, chunks=(432, 864), compression="gzip", compression_opts=4, shuffle=True, fletcher32=True)
        f.create_dataset("qual_lzf", data=qual, chunks=(432, 864), compression="lzf")
        f.create_dataset("qual_raw", data=qual, chunks=(432, 864))
    # append history: day k file holds days 0..k along an unlimited time axis
    hist.append((sst, qual))
    with netCDF4.Dataset(os.path.join(mk("v-append"), tag + ".nc"), "w", format="NETCDF4") as ds:
        ds.createDimension("time", None); ds.createDimension("lat", sst.shape[0]); ds.createDimension("lon", sst.shape[1])
        v = ds.createVariable("sst", "i2", ("time", "lat", "lon"), zlib=True, complevel=4, shuffle=True, chunksizes=(1, 540, 1080), fill_value=np.int16(-32767))
        v.set_auto_maskandscale(False)
        for k, (s, _) in enumerate(hist):
            v[k] = s
    g = zarr.open_group(os.path.join(mk("v-z2zlib"), tag), mode="w", zarr_format=2)
    from numcodecs import Zlib
    g.create_array("sst", data=sst, chunks=(540, 1080), compressors=Zlib(level=5), fill_value=-32767)
    g.create_array("qual_sst", data=qual, chunks=(540, 1080), compressors=Zlib(level=5), fill_value=0)
    g = zarr.open_group(os.path.join(mk("v-z3gz"), tag), mode="w", zarr_format=3)
    for name, arr in (("sst", sst), ("qual_sst", qual)):
        a = g.create_array(name, shape=arr.shape, dtype=arr.dtype, chunks=(270, 540), shards=(1080, 2160),
                           compressors=GzipCodec(level=5), fill_value=-32767 if name == "sst" else 0)
        a[...] = arr
rng = np.random.default_rng(45)
with h5py.File(os.path.join(mk("v-rand"), "rand.h5"), "w") as f:
    f.create_dataset("u", data=rng.random((2048, 2048), dtype=np.float32), chunks=(256, 256), compression="gzip", compression_opts=4, shuffle=True)
print("ok")
