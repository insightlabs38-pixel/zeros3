#!/usr/bin/env python3
"""inspect_h5.py FILE...: byte/cost map of an HDF5/NetCDF4 file with trusted h5py (no plugins, no external links
followed). Per dataset: dtype, shape, layout, chunk shape, filter pipeline, chunk count, stored bytes, fill chunks;
per file: chunk bytes vs metadata/free bytes, and exact zlib replay of every deflate chunk (level 1-9, zlib default
strategy/memlevel) as the test of whether stored compressed bytes are reproducible from decoded values."""
import sys, os, zlib, json, hashlib, collections
os.environ.setdefault("HDF5_PLUGIN_PATH", "/nonexistent")
import h5py, numpy as np

def chunks_of(ds):
    out = []
    try:
        n = ds.id.get_num_chunks()
    except Exception:
        return out
    for i in range(n):
        ci = ds.id.get_chunk_info(i)
        out.append((ci.byte_offset, ci.size, ci.filter_mask, tuple(ci.chunk_offset)))
    return out

def replay_level(raw, plain_len):
    """returns level (1-9) whose zlib.compress reproduces raw exactly, else None."""
    try:
        plain = zlib.decompress(raw)
    except Exception:
        return None, None
    for lv in (4, 6, 1, 2, 3, 5, 7, 8, 9):
        if zlib.compress(plain, lv) == raw:
            return lv, plain
    return None, plain

def main(paths, replay=True):
    for p in paths:
        size = os.path.getsize(p)
        f = h5py.File(p, "r")
        sb = f.id.get_create_plist()
        info = {"file": os.path.basename(p), "size": size, "userblock": sb.get_userblock(),
                "libver": str(f.libver), "datasets": []}
        covered = 0
        levels = collections.Counter()
        fill_chunks = 0
        def visit(name, obj):
            nonlocal covered, fill_chunks
            if not isinstance(obj, h5py.Dataset):
                return
            dcpl = obj.id.get_create_plist()
            layout = {0: "compact", 1: "contiguous", 2: "chunked", 3: "virtual"}.get(dcpl.get_layout(), "?")
            filters = [dcpl.get_filter(i)[0:3] for i in range(dcpl.get_nfilters())] if layout == "chunked" else []
            d = {"name": name, "dtype": obj.dtype.str, "shape": obj.shape, "layout": layout, "chunks": obj.chunks,
                 "filters": [(fl[0], fl[2]) for fl in filters], "storage": obj.id.get_storage_size()}
            if layout == "contiguous":
                off = obj.id.get_offset()
                d["offset"] = off
                if off is not None:
                    covered += obj.id.get_storage_size()
            elif layout == "chunked":
                cs = chunks_of(obj)
                d["nchunks"] = len(cs)
                d["chunk_bytes"] = sum(c[1] for c in cs)
                covered += d["chunk_bytes"]
                if cs:
                    d["chunk_size_min_max"] = (min(c[1] for c in cs), max(c[1] for c in cs))
                hashes = collections.Counter()
                if replay and any(fl[0] == 1 for fl in filters):
                    with open(p, "rb") as fh:
                        for off, n, mask, _ in cs:
                            fh.seek(off); raw = fh.read(n)
                            hashes[hashlib.sha256(raw).hexdigest()] += 1
                            if mask:
                                levels["masked"] += 1; continue
                            lv, _ = replay_level(raw, None)
                            levels[lv if lv else "no-replay"] += 1
                    dup = sum(v - 1 for v in hashes.values() if v > 1)
                    fill_chunks += dup
                    d["dup_chunks"] = dup
            info["datasets"].append(d)
        f.visititems(visit)
        f.close()
        info["data_bytes"] = covered
        info["meta_free_bytes"] = size - covered
        info["deflate_chunk_replay"] = dict(levels)
        print(json.dumps(info, default=str))

if __name__ == "__main__":
    main(sys.argv[1:])
