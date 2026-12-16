#!/usr/bin/env python3
"""ceil.py FILE... : value-level lossless ceilings of the chunked integer/float datasets of a NetCDF4/HDF5 history
(files in order). Every transform is exact (wrapping integer arithmetic or bit-pattern XOR on the raw values; NaN
and signed-zero bit patterns kept). Prints, per dataset and file: stored chunk bytes (the file's own encoding), and
solid zstd-19 of: raw, byte-shuffled raw, spatial 2-D Lorenzo residual, temporal residual vs the previous file,
temporal XOR; plus zfp reversible (int32 or float) and fpzip lossless (float only) in a separate venv."""
import sys, os, json, subprocess
os.environ.setdefault("HDF5_PLUGIN_PATH", "/nonexistent")
import numpy as np, h5py, zstandard

Z = zstandard.ZstdCompressor(level=19)
def zs(b):
    return len(Z.compress(b))
def shuf(a):
    b = np.ascontiguousarray(a).view(np.uint8).reshape(-1, a.dtype.itemsize)
    return np.ascontiguousarray(b.T).tobytes()
def uview(a):
    return a.view({1: np.uint8, 2: np.uint16, 4: np.uint32, 8: np.uint64}[a.dtype.itemsize])
def lorenzo(a):
    u = uview(a).astype(np.int64)
    r = u.copy()
    r[1:, :] -= u[:-1, :]
    r[:, 1:] -= u[:, :-1]
    r[1:, 1:] += u[:-1, :-1]
    return (r & ((1 << (8 * a.dtype.itemsize)) - 1)).astype(uview(a).dtype)
def zfp_fpzip(a, venvz):
    p = "/tmp/f45ceil.npy"
    np.save(p, a)
    out = subprocess.run([venvz, "-I", os.path.join(os.path.dirname(__file__), "ceil_zfp.py"), p], capture_output=True, text=True)
    return json.loads(out.stdout) if out.returncode == 0 else {"err": out.stderr[-200:]}

def main(paths, venvz):
    prev = {}
    for p in paths:
        f = h5py.File(p, "r")
        names = []
        f.visititems(lambda n, o: names.append(n) if isinstance(o, h5py.Dataset) and o.chunks and o.ndim == 2 else None)
        for n in names:
            ds = f[n]
            a = ds[...]  # raw stored values (no scale/offset applied by h5py)
            stored = sum(ds.id.get_chunk_info(i).size for i in range(ds.id.get_num_chunks()))
            r = {"file": os.path.basename(p), "ds": n, "dtype": a.dtype.str, "shape": a.shape, "raw": a.nbytes, "stored": stored,
                 "zs_raw": zs(a.tobytes()), "zs_shuf": zs(shuf(a)), "zs_lorenzo_shuf": zs(shuf(lorenzo(a)))}
            if n in prev and prev[n].shape == a.shape:
                d = (uview(a).astype(np.int64) - uview(prev[n]).astype(np.int64)) & ((1 << (8 * a.dtype.itemsize)) - 1)
                d = d.astype(uview(a).dtype)
                r["zs_tdiff_shuf"] = zs(shuf(d))
                r["zs_txor_shuf"] = zs(shuf(uview(a) ^ uview(prev[n])))
                # both history arrays in one solid zstd stream (generic codec with temporal context), minus prev alone
                r["zs_pair_minus_prev"] = len(zstandard.ZstdCompressor(
                    compression_params=zstandard.ZstdCompressionParameters.from_level(19, window_log=27)).compress(shuf(prev[n]) + shuf(a))) - zs(shuf(prev[n]))
            if a.dtype.kind in "fi" and a.dtype.itemsize >= 2:
                r.update(zfp_fpzip(a, venvz))
            print(json.dumps(r), flush=True)
            prev[n] = a
        f.close()

if __name__ == "__main__":
    main(sys.argv[1:], os.environ.get("VENVZ", "/home/user/f45/venvz/bin/python"))
