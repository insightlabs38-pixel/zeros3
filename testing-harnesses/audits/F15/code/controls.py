#!/usr/bin/env python3
"""F15 external reference controls (never engine runtime): absolute bytes per family under several access
contracts. Run with the scratch venv (zstandard 0.23.0, brotli 1.1.0, pyppmd 1.1.1) and -I.
usage: controls.py PANEL OUT.jsonl FAMILY[,FAMILY...] [lanes]
Contracts: obj = each object independently decodable; blk64 = each 64 KiB block of each object
independently decodable (the engine's cold record geometry, no dictionary); dict = obj plus one shared
dictionary per family whose compressed size is charged once; cond = each version coded given the previous
version (zstd patch-from, xz of prev+cur minus xz of prev) - a pairwise-delta control; solid = the whole
family as one stream (weaker contract: no independent object access), reported for reference only."""
import hashlib, json, lzma, sys, time, zlib
from pathlib import Path
import zstandard, brotli, pyppmd

panel, out, fams = Path(sys.argv[1]), sys.argv[2], sys.argv[3].split(",")
lanes = sys.argv[4].split(",") if len(sys.argv) > 4 else ["obj", "blk64", "dict", "cond", "solid"]
man = [l.rstrip("\n").split("\t") for l in open(panel / "manifest.tsv")][1:]

def xz(b, preset=6, filters=None):
    if filters: return lzma.compress(b, format=lzma.FORMAT_RAW, filters=filters)
    return lzma.compress(b, format=lzma.FORMAT_RAW, filters=[{"id": lzma.FILTER_LZMA2, "preset": preset}])
L6 = [{"id": lzma.FILTER_LZMA2, "preset": 6}]
L9 = [{"id": lzma.FILTER_LZMA2, "preset": 9 | lzma.PRESET_EXTREME}]
BCJ = [{"id": lzma.FILTER_X86}, {"id": lzma.FILTER_LZMA2, "preset": 6}]
z19 = zstandard.ZstdCompressor(level=19)
def zstd19(b): return z19.compress(b)
def br11(b): return brotli.compress(b, quality=11, lgwin=24)
def ppmd(b, order=6, mem=64 << 20):
    c = pyppmd.Ppmd7Encoder(order, mem); return c.encode(b) + c.flush()
def zl6(b): return zlib.compress(b, 6)
CODECS = {"zlib6": zl6, "lzma6": lambda b: xz(b, filters=L6), "lzma9e": lambda b: xz(b, filters=L9), "zstd19": zstd19,
          "brotli11": br11, "ppmd6": ppmd, "lzma6bcj": lambda b: xz(b, filters=BCJ)}

def blocks(b, n=64 << 10): return [b[i:i + n] for i in range(0, len(b), n)] or [b""]
def mn(c, b): return min(len(c), len(b))  # the engine's stored/raw fallback (1/16 rule ignored)

def emit(row):
    with open(out, "a") as f: f.write(json.dumps(row) + "\n")
    print(json.dumps(row), flush=True)

for fam in fams:
    rows = [r for r in man if r[0] == fam]
    objs, seen = [], set()  # distinct objects (the engine stores a duplicate once)
    for r in rows:
        d = (panel / fam / r[3]).read_bytes()
        assert hashlib.sha256(d).hexdigest() == r[5]
        if r[5] not in seen:
            seen.add(r[5]); objs.append((r[3], d))
    logical = sum(len(d) for _, d in objs)
    kind = rows[0][2]
    base = {"family": fam, "kind": kind, "objects": len(objs), "logical": logical}
    if "obj" in lanes:
        for cn, f in CODECS.items():
            if cn == "lzma6bcj" and fam not in ("esb-elf", "binA", "binB", "rollup-node"): continue
            if cn == "ppmd6" and logical > 60 << 20: continue
            t0 = time.process_time(); tot = sum(mn(f(d), d) for _, d in objs)
            emit({**base, "contract": "obj", "codec": cn, "bytes": tot, "cpu_s": round(time.process_time() - t0, 2)})
    if "blk64" in lanes:
        for cn in ["zlib6", "lzma6", "zstd19", "ppmd6"] + (["lzma6bcj"] if fam in ("esb-elf", "binA", "binB", "rollup-node") else []):
            f = CODECS[cn]; t0 = time.process_time()
            tot = sum(mn(f(b), b) for _, d in objs for b in blocks(d))
            emit({**base, "contract": "blk64", "codec": cn, "bytes": tot, "cpu_s": round(time.process_time() - t0, 2)})
    if "dict" in lanes:
        # zstd trained dictionaries (COVER) on the family's own objects (blocks for big objects)
        samples = [b for _, d in objs for b in blocks(d, 16 << 10)]
        for dsz in [32 << 10, 112 << 10, 1 << 20]:
            if sum(map(len, samples)) < 4 * dsz: continue
            t0 = time.process_time()
            try:
                zd = zstandard.train_dictionary(dsz, samples, level=19, threads=1)
            except Exception as e:
                emit({**base, "contract": "dict", "codec": "zstd19", "dict": dsz, "error": str(e)}); continue
            cc = zstandard.ZstdCompressor(level=19, dict_data=zd)
            per = sum(mn(cc.compress(b), b) for _, d in objs for b in blocks(d))
            dz = len(xz(zd.as_bytes(), filters=L9))
            emit({**base, "contract": "dict", "codec": "zstd19-blk64", "dict": dsz, "dict_stored": dz, "bytes": per + dz, "payload": per, "cpu_s": round(time.process_time() - t0, 2)})
    if "cond" in lanes and kind == "V":
        tot_z, tot_x = len(zstd19(objs[0][1])), len(xz(objs[0][1], filters=L9))
        for (_, p), (_, c) in zip(objs, objs[1:]):
            cp = zstandard.ZstdCompressor(level=19, dict_data=zstandard.ZstdCompressionDict(p, dict_type=zstandard.DICT_TYPE_RAWCONTENT),
                                          compression_params=zstandard.ZstdCompressionParameters.from_level(19, window_log=27, enable_ldm=True))
            tot_z += len(cp.compress(c))
            tot_x += len(xz(p + c, filters=L9)) - len(xz(p, filters=L9))
        emit({**base, "contract": "cond", "codec": "zstd19-patchfrom(prev)", "bytes": tot_z})
        emit({**base, "contract": "cond", "codec": "lzma9e-conditional(prev)", "bytes": tot_x})
    if "solid" in lanes:
        cat = b"".join(d for _, d in objs)
        for cn in ["lzma9e", "zstd19"] + (["ppmd6"] if logical < 60 << 20 else []):
            f = CODECS[cn] if cn != "zstd19" else (lambda b: zstandard.ZstdCompressor(level=19, compression_params=zstandard.ZstdCompressionParameters.from_level(19, window_log=27, enable_ldm=True)).compress(b))
            t0 = time.process_time()
            emit({**base, "contract": "solid", "codec": cn, "bytes": len(f(cat)), "cpu_s": round(time.process_time() - t0, 2)})
