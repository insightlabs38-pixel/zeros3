#!/usr/bin/env python3
"""F43 standalone residual formats (independent of the engine; comparator for the XD envelope).

usage: residfmt.py <corpus_dir> [ids...]

For each single-version generated workload with one base, the base stream is regenerated here (NumPy/Python,
from the producer's recipe fields; only ops 19 PCG64, 17 Philox, 18 SplitMix, 3 iramp8, 4 framp) and compared
with the version over its declared extents. Formats (sizes in bytes; deflate = zlib level 9, xz = lzma preset 6):
  patch      sorted runs: varint gap, varint length, raw new bytes (a VCDIFF-like ADD list without COPY)
  patchx     same, but the run bytes are XOR with the base (a bit-patch)
  wsub/wxor  numeric only: whole-array word residual (target - base mod 2^w, or XOR), then deflate/xz
Literal gaps between declared extents are counted raw in every format. Prints RESID rows.
"""
import json, lzma, os, struct, sys, zlib
import numpy as np

def varint(n):
    out = bytearray()
    while True:
        b = n & 0x7F; n >>= 7
        if n: out.append(b | 0x80)
        else: out.append(b); return bytes(out)

def regen(r):
    op, n, off = r["Op"], r["Size"], r.get("Off", 0)
    if op == 19:
        bg = np.random.PCG64(0); st = bg.state
        st["state"] = {"state": (r["Hi"] << 64) | r["Lo"], "inc": (r["IHi"] << 64) | r["ILo"]}
        bg.state = st
        return np.random.Generator(bg).bytes(off + n)[off:]
    if op == 17:
        bg = np.random.Philox(key=0); st = bg.state
        st["state"] = {"counter": np.array(r["Ctr"], dtype=np.uint64), "key": np.array(r["Key"], dtype=np.uint64)}
        st["buffer"] = np.zeros(4, dtype=np.uint64); st["buffer_pos"] = 4; st["has_uint32"] = 0; st["uinteger"] = 0
        bg.state = st
        return np.random.Generator(bg).bytes(off + n)[off:]
    if op == 18:
        M = 2**64 - 1; z = r["Start"]; buf = bytearray()
        for _ in range((off + n + 7) // 8):
            z = (z + 0x9E3779B97F4A7C15) & M
            x = z; x = ((x ^ (x >> 30)) * 0xBF58476D1CE4E5B9) & M
            x = ((x ^ (x >> 27)) * 0x94D049BB133111EB) & M
            buf += struct.pack("<Q", x ^ (x >> 31))
        return bytes(buf[off:off + n])
    if op == 3 and r["Width"] == 8:
        k = n // 8
        return (np.arange(k, dtype=np.uint64) * np.uint64(r["Step"]) + np.uint64(r["Start"])).astype("<u8").tobytes()
    if op == 4:
        k = n // r["Width"]
        if r["Width"] == 8:
            a = np.float64(r["FStart"]) + np.arange(k, dtype=np.float64) * np.float64(r["FStep"])
            return None  # framp is not a plain multiply in the engine; compared through the version's own arange below
        return None
    return None

def main():
    d = sys.argv[1]; ids = set(sys.argv[2:])
    W = json.load(open(os.path.join(d, "manifest.json")))
    for w in W:
        if (ids and w["id"] not in ids) or w["control"] or len(w["recipes"]) != 1 or len(w["versions"]) != 1:
            continue
        v = w["versions"][0]
        tgt = open(os.path.join(d, w["id"], os.path.basename(v["file"])), "rb").read()
        base = regen(w["recipes"][0])
        if base is None:
            # framp: the producer's unedited arange is the base (same expression as corpus.py); rebuild it there
            r = w["recipes"][0]; wd = r["Width"]; k = r["Size"] // wd
            dt = np.float64 if wd == 8 else np.float32
            base = None
            for start, step in ((0.0, 0.001), (1.5, 0.25)):   # the two framp producers in corpus.py
                a = np.arange(start, start + step * k, step, dtype=dt)[:k].tobytes()
                if len(a) == r["Size"] and np.frombuffer(a[:wd], dtype=dt)[0] == r["FStart"]:
                    base = a
            if base is None:
                continue
        raw = 0; patch = bytearray(); patchx = bytearray(); runs = 0; diffb = 0
        tpos = 0
        for e in v["declared"]:
            raw += e["TPos"] - tpos
            t = np.frombuffer(tgt, dtype=np.uint8)[e["TPos"]:e["TPos"] + e["N"]]
            g = np.frombuffer(base, dtype=np.uint8)[e["Off"]:e["Off"] + e["N"]]
            if len(g) != len(t):
                break
            idx = np.flatnonzero(t != g); diffb += len(idx)
            last = 0; i = 0
            while i < len(idx):
                j = i
                while j + 1 < len(idx) and idx[j + 1] <= idx[j] + 2:  # join runs split by one equal byte
                    j += 1
                a, b = int(idx[i]), int(idx[j]) + 1
                hdr = varint(a - last) + varint(b - a)
                patch += hdr + t[a:b].tobytes(); patchx += hdr + (t[a:b] ^ g[a:b]).tobytes()
                last = b; runs += 1; i = j + 1
            tpos = e["TPos"] + e["N"]
        raw += len(tgt) - tpos
        row = dict(id=w["id"], size=len(tgt), diff_bytes=diffb, runs=runs, literal_gaps=raw,
                   patch=len(patch) + raw, patch_deflate=len(zlib.compress(bytes(patch), 9)) + raw,
                   patchx_deflate=len(zlib.compress(bytes(patchx), 9)) + raw, patchx_xz=len(lzma.compress(bytes(patchx))) + raw)
        fam = w["family"]
        if fam.startswith("numeric") and len(base) == len(tgt):
            wd = w["recipes"][0].get("Width", 8); dt = "<u8" if wd == 8 else "<u4"
            T = np.frombuffer(tgt, dtype=dt); G = np.frombuffer(base, dtype=dt)
            sub = (T - G).astype(dt).tobytes(); xr = (T ^ G).astype(dt).tobytes()
            row.update(wsub_deflate=len(zlib.compress(sub, 9)), wsub_xz=len(lzma.compress(sub)),
                       wxor_deflate=len(zlib.compress(xr, 9)), wxor_xz=len(lzma.compress(xr)),
                       plain_deflate=len(zlib.compress(tgt, 9)), plain_xz=len(lzma.compress(tgt)))
        print("RESID\t" + "\t".join(f"{k}={v}" for k, v in row.items()), flush=True)

main()
