"""E5 array control: an HDF5 file (not Parquet) in ZeroS3. Per arm: PUT; chunk list; kerchunk reference catalog
(byte ranges of the HDF5 chunks) stored as an object; an exact Zarr v2 projection whose chunk objects are composed
from those ranges; reads of a time block and of a point series by h5py over s3fs, by zarr over the catalog and by
zarr over the projection, all checked against local h5py; requests and bytes through the counting proxy."""
import argparse, base64, json, os, subprocess, sys, time
sys.path.insert(0, "/home/user/work/code")
import zs, numpy as np
ap = argparse.ArgumentParser(); ap.add_argument("--arm"); ap.add_argument("--h5"); ap.add_argument("--tag")
a = ap.parse_args()
binary = f"{zs.WORK}/bin/zeros3-{a.arm}"; store = f"{zs.WORK}/stores/e5-{a.tag}-{a.arm}"
subprocess.run(["rm", "-rf", store]); os.makedirs(store)
port = 9320; ep = f"http://127.0.0.1:{port}"; pep = "http://127.0.0.1:9100"
def rotate(name): subprocess.run(["curl", "-s", f"{pep}/_proxy/rotate?log={zs.WORK}/raw/e5/proxy/{a.tag}-{a.arm}-{name}.jsonl"], check=True)
os.makedirs(f"{zs.WORK}/raw/e5/proxy", exist_ok=True)
import h5py, s3fs, zarr, fsspec
out = {"arm": a.arm, "tag": a.tag}
p = zs.serve(binary, store, port)
try:
    zs.mb(ep, "b"); data = open(a.h5, "rb").read()
    zs.put(ep, "b/era5.h5", data)
    zs.stop(p); s0 = zs.stats(binary, store); out["stats_put"] = {k: s0[k] for k in ("scope_unique_chunk_bytes", "scope_unique_chunk_count", "actual_store_file_bytes")}
    p = zs.serve(binary, store, port)
    fs = s3fs.S3FileSystem(key=zs.AK, secret=zs.SK, client_kwargs={"endpoint_url": pep, "region_name": "us-east-1"}, config_kwargs={"s3": {"addressing_style": "path"}}, use_listings_cache=False)
    from kerchunk.hdf import SingleHdf5ToZarr
    rotate("catalog-build"); t0 = time.perf_counter()
    with fs.open("b/era5.h5", "rb") as f:
        refs = SingleHdf5ToZarr(f, "s3://b/era5.h5", inline_threshold=0).translate()
    out["catalog_build_s"] = round(time.perf_counter() - t0, 3)
    cat = json.dumps(refs).encode(); zs.put(ep, "b/era5.refs.json", cat); out["catalog_bytes"] = len(cat)
    chunks = {k: v for k, v in refs["refs"].items() if k.startswith("msl/") and isinstance(v, list)}
    out["catalog_chunks"] = len(chunks)
    # Exact projection: metadata objects from the catalog, chunk objects composed from the source ranges.
    etag = zs.signed("HEAD", f"{ep}/b/era5.h5")[1]["ETag"].strip('"')
    reused = 0; t0 = time.perf_counter()
    for k, v in refs["refs"].items():
        if isinstance(v, str):
            zs.put(ep, f"b/proj/{k}", v.encode() if not v.startswith("base64:") else base64.b64decode(v[7:]))
        elif k.startswith("msl/") or len(v) == 3:
            _, off, ln = v
            req = {"compose_version": 1, "bucket": "b", "key": f"proj/{k}", "sources": [{"bucket": "b", "key": "era5.h5", "etag": etag}],
                   "ranges": [{"source": 0, "offset": off, "length": ln}], "size": ln}
            st, _, body = zs.signed("POST", f"{ep}/_zeros3/v1/compose", json.dumps(req).encode(), {"Content-Type": "application/json"})
            assert st == 200, body
            reused += json.loads(body)["reused_bytes"]
    out["projection_compose_s"] = round(time.perf_counter() - t0, 3); out["projection_reused_bytes"] = reused
    out["projection_chunk_bytes"] = sum(v[2] for v in chunks.values())
    zs.stop(p); s1 = zs.stats(binary, store); out["stats_proj"] = {k: s1[k] for k in ("scope_unique_chunk_bytes", "scope_unique_chunk_count", "actual_store_file_bytes")}
    p = zs.serve(binary, store, port)
    # Reads: a time block (8 steps, all of space) and a point series (all steps, one place).
    local = h5py.File(a.h5, "r")["msl"]
    sels = {"block": (slice(0, 8), slice(None), slice(None)), "point": (slice(None), 360, 720)}
    want = {n: local[s] for n, s in sels.items()}
    reads = []
    for reader in ("h5py-s3fs", "zarr-catalog", "zarr-projection"):
        for n, s in sels.items():
            rotate(f"{reader}-{n}")
            fs2 = s3fs.S3FileSystem(key=zs.AK, secret=zs.SK, client_kwargs={"endpoint_url": pep, "region_name": "us-east-1"}, config_kwargs={"s3": {"addressing_style": "path"}}, use_listings_cache=False, skip_instance_cache=True)
            t0 = time.perf_counter()
            if reader == "h5py-s3fs":
                with fs2.open("b/era5.h5", "rb") as f:
                    got = h5py.File(f, "r")["msl"][s]
            elif reader == "zarr-catalog":
                rfs = fsspec.filesystem("reference", fo=refs, remote_protocol="s3", remote_options={"key": zs.AK, "secret": zs.SK, "client_kwargs": {"endpoint_url": pep, "region_name": "us-east-1"}, "config_kwargs": {"s3": {"addressing_style": "path"}}, "skip_instance_cache": True})
                got = zarr.open_group(zarr.storage.FsspecStore(rfs, read_only=True, path=""), mode="r", zarr_format=2)["msl"][s]
            else:
                st_ = zarr.storage.FsspecStore(fs2.__class__(key=zs.AK, secret=zs.SK, client_kwargs={"endpoint_url": pep, "region_name": "us-east-1"}, config_kwargs={"s3": {"addressing_style": "path"}}, skip_instance_cache=True, asynchronous=True), read_only=True, path="b/proj")
                got = zarr.open_group(st_, mode="r", zarr_format=2)["msl"][s]
            wall = time.perf_counter() - t0
            reads.append({"reader": reader, "sel": n, "equal": bool(np.array_equal(got, want[n], equal_nan=True)), "wall_s": round(wall, 3)})
    out["reads"] = reads
finally:
    zs.stop(p)
print(json.dumps(out))
