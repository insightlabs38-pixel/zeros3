#!/usr/bin/env python3
"""F21 step 1 analytical cross-check (not the engine): conditional compressed size of each changed member of an
arrival given the same path in a candidate base, |xz(base || v)| - |xz(base)| (LZMA2, 64 MiB window, preset 1), for
the natural base b and the live versions L1, L2, and the cost of holding b's member given the same path in L1 or L2
(hold = min over L1, L2 of |xz(L || b)| - |xz(L)|). Content-level evidence of how much better the natural base is than
the best same-path live base, independent of the optimizer's pricing and discovery. Same-path only (no cross-key).
usage: python3 -I lzma_bound.py ROOT OUT.tsv WORKERS"""
import csv, lzma, os, sys
from concurrent.futures import ProcessPoolExecutor
ROOT, OUTF, W = sys.argv[1], sys.argv[2], int(sys.argv[3])
F = [{"id": lzma.FILTER_LZMA2, "preset": 1, "dict_size": 64 << 20}]
xz = lambda b: len(lzma.compress(b, format=lzma.FORMAT_RAW, filters=F))
mem = {}
for m in csv.DictReader(open(os.path.join(ROOT, "raw", "members.tsv")), delimiter="\t"):
    mem.setdefault((m["package"], m["version"]), {})[m["path"]] = m["sha256"]

def one(r):
    p, v = r["package"], r["version"]
    rd = lambda ver, path: open(os.path.join(ROOT, "corpus", p, ver, path), "rb").read()
    tot = dict(nat=0, l1=0, l2=0, alone=0, lv=0, n=0, hold=0)
    for path, sha in mem[(p, v)].items():
        if mem[(p, r["live1"])].get(path) == sha or mem[(p, r["live2"])].get(path) == sha:
            continue
        data = rd(v, path)
        alone = xz(data)
        tot["alone"] += alone; tot["lv"] += len(data); tot["n"] += 1
        for k, ver in (("nat", r["base"]), ("l1", r["live1"]), ("l2", r["live2"])):
            if path in mem[(p, ver)]:
                base = rd(ver, path)
                tot[k] += xz(base + data) - xz(base)
            else:
                tot[k] += alone
        if path in mem[(p, r["base"])]:
            b = rd(r["base"], path)
            hs = [xz(rd(ver, path) + b) - xz(rd(ver, path)) for ver in (r["live1"], r["live2"]) if path in mem[(p, ver)]]
            tot["hold"] += min(hs) if hs else xz(b)
    return p, v, tot

rows = [r for r in csv.DictReader(open(os.path.join(ROOT, "raw", "arrivals.tsv")), delimiter="\t")
        if (r["package"], r["version"]) not in {("axios", "0.30.4")}]
with ProcessPoolExecutor(W) as ex, open(OUTF, "w") as f:
    f.write("package\tversion\tmembers\tL_v\txz_alone\txz_nat\txz_l1\txz_l2\txz_hold\n")
    for p, v, t in ex.map(one, rows):
        f.write(f"{p}\t{v}\t{t['n']}\t{t['lv']}\t{t['alone']}\t{t['nat']}\t{t['l1']}\t{t['l2']}\t{t['hold']}\n")
        f.flush()
