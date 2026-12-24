"""HDF5 control from authentic ERA5 values (nmasi/era5, msl): h5py writes one chunked, deflate-compressed dataset
plus coordinates (labeled generated container of authentic values)."""
import sys, numpy as np, zarr, h5py
src, out, nt = sys.argv[1], sys.argv[2], int(sys.argv[3])
g = zarr.open_group(src, mode="r")
msl = g["msl"][:nt]
with h5py.File(out, "w", libver="latest") as f:
    f.create_dataset("latitude", data=g["latitude"][:])
    f.create_dataset("longitude", data=g["longitude"][:])
    f.create_dataset("msl", data=msl, chunks=(8, 91, 180), compression="gzip", compression_opts=4)
print(out, msl.shape, msl.dtype)
