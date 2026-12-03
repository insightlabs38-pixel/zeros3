#!/usr/bin/env python3
"""F13 P1 analysis: stored bytes vs bytes fetched and decoded per small read,
for whole-block reads (the engine's decodeSpan) and prefix reads (fetch and
decode a block only up to the checkpoint that covers the read's end).

Input: the JSONL written by zeros3_f13_prefix_test.go (per-block need[]
arrays, 1 KiB plaintext granularity, plus one summary row per configuration).

Fetch model: a compressed byte range of length L inside a remote object, at a
uniformly random offset relative to the 16 KiB page grid (remotePageBytes),
costs on average P*((L-1)/P + 1) page bytes on a cold cache. Exact bytes are
reported too; page cost is computed per record (each record is one contiguous
pack range). Raw blocks inside a coded record: whole-block policy fetches the
whole raw block; prefix policy the covering checkpoint pieces. Raw records
(layout=cdc, 1/16 rule missed): both policies fetch covering 16 KiB raw pieces,
as the DF23 read index already does.

Usage: python3 -I p1_frontier.py p1_frontier.jsonl [--json out.json]
"""
import json, sys, math, bisect
from collections import defaultdict

P = 16 << 10            # remote page (zeros3.go remotePageBytes)
STEP = 1 << 10          # need[] granularity
READS = [4 << 10, 64 << 10]
GRAINS = [4 << 10, 16 << 10]
RAWG = 16 << 10          # raw-record read-index grid (rawLog 14 assumed)

def pages(L):
    return 0.0 if L <= 0 else P * ((L - 1) / P + 1)

def main():
    path = sys.argv[1]
    blocks = defaultdict(list)   # (file, mode, B) -> [block rows]
    cfgs = {}
    for line in open(path):
        d = json.loads(line)
        if "logical" in d:
            cfgs[(d["f"], d["m"], d["B"])] = d
        else:
            blocks[(d["f"], d["m"], d["B"])].append(d)
    out = []
    for key in sorted(cfgs):
        f, m, B = key
        cfg = cfgs[key]
        bl = sorted(blocks[key], key=lambda r: r["i"])
        assert len(bl) == cfg["blocks"], key
        # block start offsets in logical space
        starts, o = [], 0
        for b in bl:
            starts.append(o); o += b["raw"]
        logical = o
        assert logical == cfg["logical"]
        fixed = cfg.get("layout", "fixed") == "fixed"
        row = {"file": f, "mode": m, "B": B, "layout": cfg.get("layout", "fixed"), "records": cfg.get("records", 1),
               "raw_records": cfg.get("raw_records", 0), "logical": logical,
               "stored": cfg["stored"] + cfg["dict_stored"], "dict_stored": cfg["dict_stored"],
               "raw_blocks": cfg["raw_blocks"], "prefix_checks": cfg["prefix_checks"],
               "encode_s": cfg["encode_s"], "decode_s": cfg["decode_s"]}
        for R in READS:
            n = 0
            acc = defaultdict(float)
            for off in range(0, logical - R + 1, R):
                end = off + R
                first = off // B if fixed else bisect.bisect_right(starts, off) - 1
                last = (end - 1) // B if fixed else bisect.bisect_right(starts, end - 1) - 1
                per = defaultdict(lambda: defaultdict(float))  # record -> policy -> exact bytes
                dec = defaultdict(float)
                for i in range(first, last + 1):
                    b = bl[i]
                    r = b.get("r", 0)
                    lo = max(off, starts[i]) - starts[i]
                    hi = min(end, starts[i] + b["raw"]) - starts[i]
                    if b.get("rr"):
                        # raw record: the read index already serves covering 16 KiB raw pieces
                        a, c = (lo // RAWG) * RAWG, min(b["raw"], -(-hi // RAWG) * RAWG)
                        for pol in ["blk"] + [f"pre{g>>10}" for g in GRAINS]:
                            per[r][pol] += c - a
                        continue
                    per[r]["blk"] += b["st"]
                    dec["blk"] += 0 if b.get("rb") else b["raw"]
                    for g in GRAINS:
                        c = min(b["raw"], -(-hi // g) * g)
                        if b.get("rb"):
                            per[r][f"pre{g>>10}"] += c - (lo // g) * g
                        else:
                            k = min(len(b["need"]) - 1, -(-c // STEP))
                            per[r][f"pre{g>>10}"] += b["need"][k]
                            dec[f"pre{g>>10}"] += c
                for pol in ["blk"] + [f"pre{g>>10}" for g in GRAINS]:
                    ex = sum(per[r][pol] for r in per)
                    acc[f"{pol}_exact"] += ex
                    acc[f"{pol}_pages"] += sum(pages(per[r][pol]) for r in per)
                    acc[f"{pol}_decoded"] += dec[pol]
                n += 1
            for k, v in acc.items():
                row[f"r{R>>10}k_{k}"] = v / n if n else 0.0
        out.append(row)
    if "--json" in sys.argv:
        json.dump(out, open(sys.argv[sys.argv.index("--json") + 1], "w"), indent=1)
    # Aggregate over files (sum stored; read costs weighted by logical size)
    agg = defaultdict(lambda: defaultdict(float))
    for r in out:
        a = agg[(r["mode"], r["B"])]
        a["logical"] += r["logical"]; a["stored"] += r["stored"]
        for k, v in r.items():
            if k.startswith("r4k_") or k.startswith("r64k_"):
                a[k] += v * r["logical"]
    print("mode B_KiB stored ratio | 4KiB: blk_pages blk_exact blk_dec | pre16_pages pre16_exact pre16_dec | pre4_pages pre4_exact pre4_dec | 64KiB: blk_pages pre16_pages")
    for (m, B) in sorted(agg):
        a = agg[(m, B)]
        L = a["logical"]
        g = lambda k: a[k] / L
        print(f"{m:4} {B>>10:5} {int(a['stored']):10d} {a['stored']/L:.4f} | "
              f"{g('r4k_blk_pages'):8.0f} {g('r4k_blk_exact'):8.0f} {g('r4k_blk_decoded'):8.0f} | "
              f"{g('r4k_pre16_pages'):8.0f} {g('r4k_pre16_exact'):8.0f} {g('r4k_pre16_decoded'):8.0f} | "
              f"{g('r4k_pre4_pages'):8.0f} {g('r4k_pre4_exact'):8.0f} {g('r4k_pre4_decoded'):8.0f} | "
              f"{g('r64k_blk_pages'):8.0f} {g('r64k_pre16_pages'):8.0f}")

if __name__ == "__main__":
    main()
