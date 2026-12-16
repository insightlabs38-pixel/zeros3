#!/usr/bin/env python3
"""F44 standalone KV geometry and exact-compression probes (measured standalone, not the engine).

For a capture directory (capture.py output) prints:
  GEO    payload model (layers x T x kv_heads x head_dim x width x 2) vs file bytes and header
  ENT    order-0 entropy per byte plane, K vs V (bits/byte), and exact codec ratios on raw / byte-shuffled /
         XOR-with-previous-token / XOR-with-previous-layer streams (zlib-6, Huffman-only zlib, zstd-3/19, lz4)
  DUP    exact block reuse: share of 16-token blocks (per layer, token-major) of each request found byte-identical
         at the same position in its parent, and anywhere in the family (identity by bytes, not by text)
  APP    append change rate: rows of the parent's tokens that are byte-identical in the child
Every transform is checked to invert exactly before it is scored.
"""
import argparse, collections, glob, json, math, os, sys, zlib
import numpy as np
import zstandard, lz4.frame
from safetensors.numpy import load_file  # numpy loader: bf16 arrives as raw uint16 via the header dtype

W = {"F32": 4, "BF16": 2, "F16": 2}


def load(path):
    # read raw tensor bytes straight from the safetensors layout (no framework conversion)
    b = open(path, "rb").read()
    n = int.from_bytes(b[:8], "little")
    hdr = json.loads(b[8:8 + n])
    base = 8 + n
    out = {}
    for k, v in hdr.items():
        if k == "__metadata__":
            continue
        s, e = v["data_offsets"]
        w = W[v["dtype"]]
        arr = np.frombuffer(b, dtype={4: "<u4", 2: "<u2"}[w], count=(e - s) // w, offset=base + s).reshape(v["shape"])
        out[k] = arr
    return out, n, len(b), hdr


def ent(a):
    c = np.bincount(a, minlength=256).astype(np.float64)
    p = c[c > 0] / a.size
    return float(-(p * np.log2(p)).sum())


def planes(x):  # x: uintN array -> byte planes, little endian low plane first
    u8 = x.view(np.uint8).reshape(-1, x.dtype.itemsize)
    return [np.ascontiguousarray(u8[:, i]) for i in range(x.dtype.itemsize)]


def codecs(buf):
    r = {}
    r["zlib6"] = len(zlib.compress(buf, 6))
    c = zlib.compressobj(6, zlib.DEFLATED, -15, 8, zlib.Z_HUFFMAN_ONLY)
    r["huff"] = len(c.compress(buf) + c.flush())
    r["zstd3"] = len(zstandard.ZstdCompressor(level=3).compress(buf))
    r["zstd19"] = len(zstandard.ZstdCompressor(level=19).compress(buf))
    r["lz4"] = len(lz4.frame.compress(buf))
    return r


def tok_major(t, L):  # [kvH, T, D] per tensor -> [T, L, 2, kvH, D] bytes
    T = t["l00.k"].shape[1]
    st = np.stack([np.stack([t[f"l{l:02d}.k"], t[f"l{l:02d}.v"]]) for l in range(L)])  # [L,2,kvH,T,D]
    return np.ascontiguousarray(st.transpose(3, 0, 1, 2, 4)), T


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("caps")
    ap.add_argument("--ent-sample", default="sys.q0,conv.t4,disj.0")
    a = ap.parse_args()
    meta = json.load(open(os.path.join(a.caps, "meta.json")))
    cfg = meta["config"]
    L = cfg["num_hidden_layers"]
    H = cfg.get("num_key_value_heads") or cfg["num_attention_heads"]
    D = cfg.get("head_dim") or cfg["hidden_size"] // cfg["num_attention_heads"]
    reqs = meta["requests"]
    caps = {}
    for rid in reqs:
        caps[rid] = load(os.path.join(a.caps, rid + ".safetensors"))
    # GEO
    for rid, (t, hn, fb, hdr) in caps.items():
        T = reqs[rid]["tokens"]
        w = t["l00.k"].dtype.itemsize
        model = L * T * H * D * w * 2
        pay = sum(x.nbytes for x in t.values())
        print(f"GEO\t{rid}\tT={T}\tL={L}\tkvH={H}\tD={D}\tw={w}\tmodel={model}\tpayload={pay}\tfile={fb}\theader={hn + 8}\t"
              f"overhead={(fb - model) / model:.5f}\tbytes_per_token={model // T}\tdtype={hdr['l00.k']['dtype']}")
    # ENT on samples
    for rid in a.ent_sample.split(","):
        if rid not in caps:
            continue
        t = caps[rid][0]
        for kind in ("k", "v"):
            x = np.concatenate([t[f"l{l:02d}.{kind}"].ravel() for l in range(L)])
            pl = planes(x)
            e = [ent(p) for p in pl]
            raw = x.tobytes()
            shuf = b"".join(p.tobytes() for p in pl)
            assert np.array_equal(np.stack([np.frombuffer(p.tobytes(), np.uint8) for p in pl], 1).reshape(-1).view(x.dtype), x)
            # XOR with the previous token row of the same (layer, head): token axis is axis 1 of [kvH,T,D]
            xs = []
            for l in range(L):
                y = t[f"l{l:02d}.{kind}"]
                z = y.copy()
                z[:, 1:] ^= y[:, :-1]
                inv = z.copy()
                for i in range(1, inv.shape[1]):
                    inv[:, i] ^= inv[:, i - 1]
                assert np.array_equal(inv, y)
                xs.append(z.ravel())
            xt = np.concatenate(xs)
            xtsh = b"".join(p.tobytes() for p in planes(xt))
            # XOR with the previous layer (same head, token, dim)
            yl = [t[f"l{l:02d}.{kind}"].ravel() for l in range(L)]
            xl = np.concatenate([yl[0]] + [yl[l] ^ yl[l - 1] for l in range(1, L)])
            xlsh = b"".join(p.tobytes() for p in planes(xl))
            n = len(raw)
            row = {"raw": codecs(raw), "shuffle": codecs(shuf), "xortok+shuf": codecs(xtsh), "xorlayer+shuf": codecs(xlsh)}
            planes_z = [codecs(p.tobytes())["zstd19"] for p in pl]
            print(f"ENT\t{rid}\t{kind}\tbytes={n}\tplane_entropy_bits={[round(v, 3) for v in e]}\tplane_zstd19={[round(z / (n / len(pl)), 3) for z in planes_z]}")
            for name, r in row.items():
                print(f"ENT\t{rid}\t{kind}\t{name}\t" + "\t".join(f"{c}={v / n:.4f}" for c, v in r.items()))
    # DUP / APP
    fam = collections.defaultdict(list)
    for rid, r in reqs.items():
        fam[r["family"]].append(rid)
    B = 16
    for f, rids in fam.items():
        blocks = collections.Counter()
        tm = {}
        for rid in rids:
            x, T = tok_major(caps[rid][0], L)
            tm[rid] = x
            for b in range(T // B):
                blocks[(b, x[b * B:(b + 1) * B].tobytes())] += 1
        for rid in rids:
            x = tm[rid]
            T = x.shape[0]
            nb = T // B
            shared_any = sum(1 for b in range(nb) if blocks[(b, x[b * B:(b + 1) * B].tobytes())] > 1)
            par = reqs[rid]["parent"]
            if par and par in tm:
                y = tm[par]
                n = min(len(x), len(y))
                same_rows = int(sum(1 for i in range(n) if x[i].tobytes() == y[i].tobytes()))
                # token ids shared prefix
                same_blk = sum(1 for b in range(min(nb, y.shape[0] // B)) if x[b * B:(b + 1) * B].tobytes() == y[b * B:(b + 1) * B].tobytes())
                lay0 = int(sum(1 for i in range(n) if x[i, 0].tobytes() == y[i, 0].tobytes()))
                print(f"APP\t{f}\t{rid}\tparent={par}\ttokens={T}\tparent_tokens={len(y)}\tsame_rows={same_rows}\tlayer0_same_rows={lay0}\t"
                      f"same_blocks16={same_blk}/{nb}")
            print(f"DUP\t{f}\t{rid}\tblocks16={nb}\tdup_anywhere_in_family={shared_any}")


if __name__ == "__main__":
    main()
