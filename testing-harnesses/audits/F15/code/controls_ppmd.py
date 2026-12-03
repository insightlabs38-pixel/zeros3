#!/usr/bin/env python3
"""F15 PPMd prime estimate (an upper-bound style estimate, not a decodable format): each independent 64 KiB block of
each distinct object coded by PPMd (pyppmd, order 6, 64 MiB as controls.py) after the model has seen a library L, priced as
len(ppmd(L + block)) - len(ppmd(L)). The decoder would need the model snapshot after L (as codec 7 keeps the LZRC
model). Library charged once at its LZRC-stored size from the CLIB rows. Args: panel family lib.raw [sample]"""
import sys, hashlib, random, json, pyppmd
panel, fam, libp = sys.argv[1], sys.argv[2], sys.argv[3]
sample = int(sys.argv[4]) if len(sys.argv) > 4 else 0
lib = open(libp, 'rb').read()
objs, seen = [], set()
for line in list(open(f"{panel}/manifest.tsv"))[1:]:
    f = line.rstrip("\n").split("\t")
    if f[0] == fam: objs.append(f)
load = lambda f: open(f"{panel}/{f[0]}/{f[3]}", "rb").read()
blocks = []
for f in objs:
    if f[5] in seen: continue
    seen.add(f[5]); d = load(f)
    blocks += [d[i:i + 65536] for i in range(0, len(d), 65536)]
logical = sum(map(len, blocks))
rng = random.Random(15)
pick = blocks if not sample or sample >= len(blocks) else rng.sample(blocks, sample)
def enc(b):
    c = pyppmd.Ppmd7Encoder(6, 64 << 20); return len(c.encode(b) + c.flush())
base = enc(lib) if lib else 0
plain = primed = 0
for b in pick:
    plain += min(len(b), enc(b))
    primed += min(len(b), (enc(lib + b) - base) if lib else enc(b))
scale = logical / sum(map(len, pick))
print(json.dumps({"family": fam, "lib_bytes": len(lib), "blocks": len(blocks), "sampled": len(pick), "logical": logical,
                  "ppmd6_blk64": round(plain * scale), "ppmd6_blk64_primed": round(primed * scale), "scaled": scale != 1}))
