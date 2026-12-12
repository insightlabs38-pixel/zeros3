#!/usr/bin/env python3
"""prime.py MANIFEST: MODELED cross-object context for the latest version of every key (the roots a store keeps
whole). Each root compressed: alone (zstd-19); with a 64 KiB dictionary trained on the roots (counted once); with
its K=1/K=3 most similar other roots (minhash over 32-byte shingles, 64 hashes; ties by key) as a raw-content
prefix, capped at 512 KiB, where each root's first use of a base is free when that base is itself an earlier
root in key order (a decode chain); and solid (all roots, key order, window 2^27 + LDM). Context bytes = bytes a
reader must hold besides the record. Exact counts."""
import sys, hashlib, zstandard as zs
from collections import defaultdict
rows = [l.split("\t") for l in open(sys.argv[1]) if l.strip()]
last = {}
for r in rows:
    if r[0] not in last or int(r[1]) > int(last[r[0]][1]):
        last[r[0]] = r
lo = int(sys.argv[2]) if len(sys.argv) > 2 else 0          # optional size band [lo, hi) of the roots compressed;
hi = int(sys.argv[3]) if len(sys.argv) > 3 else 1 << 62     # every root stays eligible as a base
allkeys = sorted(last)
keys = allkeys
data = {k: open(last[k][5].strip(), "rb").read() for k in allkeys}
targets = [k for k in allkeys if lo <= len(data[k]) < hi]
def sig(b):
    hs = [hashlib.blake2b(b[i:i + 32], digest_size=8).digest() for i in range(0, max(1, len(b) - 31), 16)]
    return [min(int.from_bytes(hashlib.blake2b(h, digest_size=8, salt=bytes([j]) * 16).digest(), "little") for h in hs) for j in range(64)]
sigs = {k: sig(data[k]) for k in keys}
sim = lambda a, b: sum(x == y for x, y in zip(sigs[a], sigs[b])) / 64
z = zs.ZstdCompressor(level=19)
alone = sum(len(z.compress(data[k])) for k in targets)
try:
    d = zs.train_dictionary(65536, [data[k] for k in keys])
    zd = zs.ZstdCompressor(level=19, dict_data=d)
    dic = sum(len(zd.compress(data[k])) for k in targets) + len(d.as_bytes())
except Exception:
    dic = -1
out = {"band": f"{lo}-{hi}", "roots": len(targets), "logical": sum(len(data[k]) for k in targets), "alone": alone, "dict64k": dic}
for K in (1, 3):
    tot = ctx = 0
    for i, k in enumerate(targets):
        cand = sorted((x for x in keys if x != k), key=lambda x: (-sim(k, x), x))[:K]
        cand = [c for c in cand if sim(k, c) > 0.05]
        pre = b"".join(data[c] for c in cand)[-(512 << 10):]
        if pre:
            zc = zs.ZstdCompressor(level=19, dict_data=zs.ZstdCompressionDict(pre, dict_type=zs.DICT_TYPE_RAWCONTENT))
            tot += len(zc.compress(data[k])); ctx += len(pre)
        else:
            tot += len(z.compress(data[k]))
    out[f"prime_k{K}"] = tot; out[f"prime_k{K}_ctx_bytes"] = ctx
out["solid"] = len(zs.ZstdCompressor(compression_params=zs.ZstdCompressionParameters.from_level(19, window_log=27, enable_ldm=True)).compress(b"".join(data[k] for k in targets)))
print("F29PRIME\t" + sys.argv[1].split("/")[-2] + "\t" + "\t".join(f"{a}={b}" for a, b in out.items()), flush=True)
