#!/usr/bin/env python3
"""F13 P2: request/byte/storage economics of cold LZRC reads, from P1 traces.

Model (not a measurement of any provider): a cold read of a remote pack
fetches, per record it touches, the compressed range the policy needs,
rounded to the cache page grid (expected P*((L-1)/P+1) bytes at a uniformly
random grid phase). Requests: lower bound one GET per read (adjacent records
of one object share a contiguous pack range), upper bound one GET per record
touched. Prices are inputs; the defaults are the list prices fetched on
2026-12-03 (raw/p2/PRICES.md) and are illustrative, not a recommendation.

Usage: python3 -I p2_economics.py p1_cdc.jsonl [--json out.json]
"""
import json, sys, bisect
from collections import defaultdict

STEP = 1 << 10
GiB = float(1 << 30)
RAWG = 16 << 10
READ = 4 << 10
PAGES = [4 << 10, 16 << 10, 64 << 10]

# name: ($ per GET, $ per byte read, $ per stored byte-month)
SCEN = {
    "gcs_std_internet": (0.0004 / 1000, 0.12 / GiB, 0.000027397 * 730 / GiB),
    "gcs_std_inregion": (0.0004 / 1000, 0.0, 0.000027397 * 730 / GiB),
    "gcs_nearline_internet": (0.001 / 1000, (0.12 + 0.01) / GiB, 0.000013699 * 730 / GiB),
    "gcs_nearline_inregion": (0.001 / 1000, 0.01 / GiB, 0.000013699 * 730 / GiB),
    "b2_within_3x": (0.0, 0.0, 6.95 / 1e12),
}

POLICIES = [("blk", 64 << 10), ("pre16", 64 << 10), ("blk", 128 << 10), ("pre16", 128 << 10),
            ("pre4", 128 << 10), ("blk", 32 << 10), ("pre16", 256 << 10)]


def pages(L, P):
    return 0.0 if L <= 0 else P * ((L - 1) / P + 1)


def main():
    path = sys.argv[1]
    blocks, cfgs = defaultdict(list), {}
    for line in open(path):
        d = json.loads(line)
        k = (d["f"], d["m"], d["B"])
        if "logical" in d:
            cfgs[k] = d
        else:
            blocks[k].append(d)
    agg = defaultdict(lambda: defaultdict(float))
    for (f, m, B), cfg in sorted(cfgs.items()):
        bl = sorted(blocks[(f, m, B)], key=lambda r: r["i"])
        starts, o = [], 0
        for b in bl:
            starts.append(o)
            o += b["raw"]
        fixed = cfg.get("layout", "fixed") == "fixed"
        for pol, PB in POLICIES:
            if PB != B:
                continue
            a = agg[(pol, B)]
            a["logical"] += cfg["logical"]
            a["stored"] += cfg["stored"] + cfg["dict_stored"]
            a["decode_s"] += cfg["decode_s"]
            g = {"pre16": 16 << 10, "pre4": 4 << 10}.get(pol)
            n = 0
            for off in range(0, cfg["logical"] - READ + 1, READ):
                end = off + READ
                first = off // B if fixed else bisect.bisect_right(starts, off) - 1
                last = (end - 1) // B if fixed else bisect.bisect_right(starts, end - 1) - 1
                per, dec = defaultdict(float), 0.0
                for i in range(first, last + 1):
                    b = bl[i]
                    r = b.get("r", 0)
                    lo = max(off, starts[i]) - starts[i]
                    hi = min(end, starts[i] + b["raw"]) - starts[i]
                    if b.get("rr"):
                        per[r] += min(b["raw"], -(-hi // RAWG) * RAWG) - (lo // RAWG) * RAWG
                    elif g is None:
                        per[r] += b["st"]
                        dec += 0 if b.get("rb") else b["raw"]
                    else:
                        c = min(b["raw"], -(-hi // g) * g)
                        if b.get("rb"):
                            per[r] += c - (lo // g) * g
                        else:
                            per[r] += b["need"][min(len(b["need"]) - 1, -(-c // STEP))]
                            dec += c
                a["reads"] += 1
                a["recs"] += len(per)
                a["exact"] += sum(per.values())
                a["decoded"] += dec
                for P in PAGES:
                    a[f"pages{P >> 10}"] += sum(pages(v, P) for v in per.values())
                n += 1
    out = []
    for (pol, B), a in sorted(agg.items(), key=lambda kv: (kv[0][1], kv[0][0])):
        R = a["reads"]
        row = {"policy": pol, "B": B, "stored": a["stored"], "logical": a["logical"],
               "records_per_read": a["recs"] / R, "exact_per_read": a["exact"] / R,
               "decoded_per_read": a["decoded"] / R}
        for P in PAGES:
            row[f"pages{P >> 10}_per_read"] = a[f"pages{P >> 10}"] / R
        for s, (get, byte, store) in SCEN.items():
            for P in PAGES:
                bytes_ = row[f"pages{P >> 10}_per_read"]
                row[f"{s}_p{P >> 10}_usd_per_M_reads_lo"] = 1e6 * (get * 1 + byte * bytes_)
                row[f"{s}_p{P >> 10}_usd_per_M_reads_hi"] = 1e6 * (get * row["records_per_read"] + byte * bytes_)
            row[f"{s}_usd_per_logicalGiB_month"] = store * a["stored"] / a["logical"] * GiB
        out.append(row)
    if "--json" in sys.argv:
        json.dump(out, open(sys.argv[sys.argv.index("--json") + 1], "w"), indent=1)
    base = next(r for r in out if r["policy"] == "blk" and r["B"] == 64 << 10)
    print("policy B_KiB stored_vs_64K recs/read exact pages4 pages16 pages64 decoded | $/M cold 4KiB reads at 16 KiB pages (lo GET bound): "
          + " ".join(SCEN) + " | $/logical-GiB-month gcs_std")
    for r in out:
        costs = " ".join(f"{r[f'{s}_p16_usd_per_M_reads_lo']:8.3f}" for s in SCEN)
        print(f"{r['policy']:5} {r['B'] >> 10:4} {r['stored'] / base['stored'] - 1:+.4f} {r['records_per_read']:.3f} "
              f"{r['exact_per_read']:7.0f} {r['pages4_per_read']:7.0f} {r['pages16_per_read']:7.0f} {r['pages64_per_read']:7.0f} "
              f"{r['decoded_per_read']:7.0f} | {costs} | {r['gcs_std_internet_usd_per_logicalGiB_month']:.6f}")
    # Break-even: for whole-block 128 KiB vs 64 KiB baseline, how many cold 4 KiB reads per
    # logical GiB-month erase the storage saving (16 KiB pages, lo GET bound)?
    b128 = next(r for r in out if r["policy"] == "blk" and r["B"] == 128 << 10)
    for s in SCEN:
        dstore = base[f"{s}_usd_per_logicalGiB_month"] - b128[f"{s}_usd_per_logicalGiB_month"]
        dread = (b128[f"{s}_p16_usd_per_M_reads_lo"] - base[f"{s}_p16_usd_per_M_reads_lo"]) / 1e6
        be = dstore / dread if dread > 0 else float("inf")
        print(f"break-even blk128 vs blk64 {s}: storage saving ${dstore:.3e}/logical-GiB-month, "
              f"extra ${dread:.3e}/read -> {be:.1f} cold 4 KiB reads per logical GiB-month")


if __name__ == "__main__":
    main()
