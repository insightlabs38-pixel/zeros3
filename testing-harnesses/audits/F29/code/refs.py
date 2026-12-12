#!/usr/bin/env python3
"""refs.py RECEIPT MANIFEST [PHASE...]: reference compressors over the live set a TestF29Lab receipt printed
(F29LIVE phase key sha256), distinct contents only (a store deduplicates identical versions for free).
Prints one F29REF line per phase:
  logical      sum of distinct live content bytes
  indep_xz     xz -9e of every content alone (sum)        indep_zstd   zstd -19 of every content alone (sum)
  key_xz       xz -9e of each key's history concatenated oldest->newest (sum over keys)
  solid_xz     xz -9e of every key's history concatenated in key order (one stream; not random-access)
  solid_zstd   zstd -19 --long=27 of the same stream
  roots_*      the same over each key's newest live content only (current versions)
Run with python3 -I (zstandard from the venv at /home/user/venv)."""
import hashlib, lzma, os, sys, json
from collections import OrderedDict
sys.path.insert(0, "/home/user/venv/lib/python3.13/site-packages")
import zstandard
CACHE = "/home/user/w/refcache.json"
cache = json.load(open(CACHE)) if os.path.exists(CACHE) else {}
def xz(b):
    k = "xz:" + hashlib.sha256(b).hexdigest()
    if k not in cache:
        cache[k] = len(lzma.compress(b, preset=9 | lzma.PRESET_EXTREME))
    return cache[k]
def zs(b, long=False):
    k = ("zl:" if long else "zs:") + hashlib.sha256(b).hexdigest()
    if k not in cache:
        p = zstandard.ZstdCompressionParameters.from_level(19, window_log=27 if long else 0, enable_ldm=long)
        cache[k] = len(zstandard.ZstdCompressor(compression_params=p).compress(b))
    return cache[k]
receipt, manifest = sys.argv[1], sys.argv[2]
want = set(sys.argv[3:])
path = {}
for l in open(manifest):
    f = l.rstrip("\n").split("\t")
    if len(f) >= 6:
        path[f[3]] = f[5]
live = OrderedDict()
for l in open(receipt):
    if l.startswith("F29LIVE"):
        _, ph, key, sha = l.rstrip("\n").split("\t")
        live.setdefault(ph, OrderedDict()).setdefault(key, []).append(sha)
for ph, keys in live.items():
    if want and ph not in want:
        continue
    seen, out = set(), {"logical": 0, "indep_xz": 0, "indep_zstd": 0, "key_xz": 0, "roots_logical": 0, "roots_indep_xz": 0}
    stream, roots = [], []
    for key in sorted(keys):
        hist = []
        for sha in keys[key]:
            if sha in seen:
                continue
            seen.add(sha)
            b = open(path[sha], "rb").read()
            out["logical"] += len(b); out["indep_xz"] += xz(b); out["indep_zstd"] += zs(b)
            hist.append(b)
        if hist:
            out["key_xz"] += xz(b"".join(hist))
            stream.extend(hist)
        cur = keys[key][-1]
        rb = open(path[cur], "rb").read()
        roots.append(rb)
        out["roots_logical"] += len(rb); out["roots_indep_xz"] += xz(rb)
    sb = b"".join(stream)
    out["solid_xz"] = xz(sb); out["solid_zstd"] = zs(sb, True)
    out["roots_solid_xz"] = xz(b"".join(roots))
    out["contents"] = len(seen); out["keys"] = len(keys)
    print("F29REF\t" + ph + "\t" + "\t".join(f"{k}={v}" for k, v in out.items()), flush=True)
    json.dump(cache, open(CACHE + ".tmp", "w")); os.replace(CACHE + ".tmp", CACHE)
