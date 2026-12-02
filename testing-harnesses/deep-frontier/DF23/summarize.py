#!/usr/bin/env python3
"""Summarize DF23 receipts: python3 -I summarize.py raw/*.jsonl

Prints per-category codec ratios (LZRC and DEFLATE-6, tables and dictionaries
charged), the entropy attribution, the cold-read matrix, the read-ahead
comparison and the disk-cache passes, from whichever receipt kinds are given.
"""
import collections
import json
import sys

CATS = ["source", "binary", "database", "logjson", "model", "entropy"]


def rows(paths):
    for p in paths:
        with open(p) as f:
            for line in f:
                line = line.strip()
                if line:
                    yield p, json.loads(line)


def codecs(rs):
    agg = collections.defaultdict(lambda: [0, 0, 0.0, 0.0, 0])
    for r in rs:
        for k in (r["category"], "ALL"):
            a = agg[(r.get("set", ""), k, r["codec"], r["block"])]
            a[0] += r["logical"]
            a[1] += r["stored"] + r["table"]
            a[2] += r["encode_s"]
            a[3] += r["decode_s"]
            a[4] += r["decoded"]
    sets = sorted({k[0] for k in agg})
    for st in sets:
        print(f"\n## codecs ({st or 'set'}): stored/logical, LZRC vs DEFLATE-6 at the same block size")
        for cat in CATS + ["ALL"]:
            out = []
            for bs in (0, 16384, 32768, 65536):
                d, z = agg.get((st, cat, "deflate6", bs)), agg.get((st, cat, "lzrc", bs))
                if d and z and d[0]:
                    out.append(f"{bs >> 10 or 'whole':>5} d={d[1] / d[0]:.3f} z={z[1] / z[0]:.3f} ({z[1] / d[1] - 1:+.1%})")
            if out:
                print(f"  {cat:9s}", " | ".join(out))
        for c in ("deflate6", "lzrc"):
            a = agg.get((st, "ALL", c, 65536))
            if a and a[2] and a[3]:
                print(f"  {c}: encode {a[0] / a[2] / 1e6:.1f} MB/s, decode {a[4] / a[3] / 1e6:.0f} MB/s (64 KiB blocks, one core)")


def dicts(rs):
    agg = collections.defaultdict(lambda: [0, 0])
    for r in rs:
        for k in (r["category"], "ALL"):
            a = agg[(k, r["variant"], r["block"])]
            a[0] += r["logical"]
            a[1] += r["total"]
    print("\n## pack dictionaries (all copies charged), vs codec 2 (DEFLATE + dictionary)")
    for bs in sorted({k[2] for k in agg}):
        for cat in CATS + ["ALL"]:
            d = agg.get((cat, "deflate-dict", bs))
            if not d:
                continue
            parts = [f"{v}={agg[(cat, v, bs)][1] / d[1] - 1:+.1%}" for v in ("lzrc-nodict", "lzrc-window", "lzrc-warm", "lzrc-warm64") if (cat, v, bs) in agg]
            print(f"  {bs >> 10:>2}K {cat:9s} codec2={d[1] / d[0]:.3f}", " ".join(parts))


def entropy(rs):
    print("\n## where LZRC's bits go (64 KiB blocks; bytes per logical MiB)")
    for r in rs:
        mib = r["logical"] / 2**20
        lit = r["lit_bytes"] + r["matched_lit_bytes"]
        print(f"  {r['object'][:24]:24s} lzrc {r['lzrc_bytes'] / mib:8.0f} deflate {r['deflate_bytes'] / mib:8.0f} | literals {lit / mib:7.0f}"
              f" (static o0 {r['static_o0_literal_bytes'] / mib:7.0f}, o1 {r['static_o1_literal_bytes'] / mib:7.0f}) matches {r['match_bytes'] / mib:6.0f}"
              f" reps {(r['rep_bytes'] + r['short_bytes']) / mib:6.0f} | raw order-0 {r['raw_order0_bytes'] / mib:8.0f}")


def cold(rs):
    print("\n## cold encodings: remote bytes and reads (cold cache)")
    for r in rs:
        if "Codecs" in r:
            o = r["Offload"]
            print(f"  fixture {r['Set']:7s} {r['Encoding']:11s} remote {o['object_bytes']:>11,} stub {o['stub_allocated_bytes']:>9,}"
                  f" recode CPU {r.get('RecodeCPUS', 0):5.1f} s")
    for r in rs:
        if "Op" in r:
            print(f"  {r['Set']:7s} {r['Encoding']:11s} {r['Net']:7s} {r['Op']:5s} p50 {r['P50ms']:7.1f} p95 {r['P95ms']:7.1f} p99 {r['P99ms']:7.1f}"
                  f" {r['MBps']:7.1f} MB/s GETs/op {r.get('GetsPerOp', 0):5.2f} overfetch {r.get('Overfetch', 0):6.2f} CPU {r['CPUms']} ms")


def ahead(rs):
    print("\n## read-ahead: fixed (DF22 default) vs adaptive")
    by = collections.defaultdict(dict)
    for r in rs:
        if "Config" in r and "Op" in r:
            by[(r["Set"], r["RTTms"], r["Mbit"], r["Op"])][r["Config"]] = r
    for k in sorted(by):
        line = f"  {k[0]:7s} {k[1]:>2} ms {k[2]:>4} Mbit {k[3]:5s}"
        for c in ("naive", "default", "adaptive"):
            r = by[k].get(c)
            if r:
                line += f" | {c} p50 {r['P50ms']:6.0f} p95 {r['P95ms']:6.0f} {r['MBps']:5.1f} MB/s GETs {r['GetsPerOp']:4.1f}"
        print(line)


def disk(rs):
    print("\n## disk cache: two passes with a restart between")
    for r in rs:
        print(f"  {r['Set']:7s} {r['Net']} {r['Scenario']:6s} {r['Pass']:7s} p50 {r['P50ms']:6.1f} p95 {r['P95ms']:6.1f} wall {r['WallMs']:6d} ms"
              f" GETs {r['Gets']:4d} net {r['NetBytesIn']:>11,} disk hits {r['DiskHits']:5d} writes {r['DiskWrites']:5d}")


def main():
    kinds = collections.defaultdict(list)
    for _, r in rows(sys.argv[1:]):
        cell = r.get("cell") or r.get("Cell", "")
        if cell.startswith("codec/"):
            kinds["codec"].append(r)
        elif cell.startswith("dict/"):
            kinds["dict"].append(r)
        elif cell.startswith("entropy/"):
            kinds["entropy"].append(r)
        elif cell.startswith(("cold/", "coldfixture/")):
            kinds["cold"].append(r)
        elif cell.startswith("disk/"):
            kinds["disk"].append(r)
        elif cell.startswith("read/"):
            kinds["ahead"].append(r)
    for name, fn in (("codec", codecs), ("dict", dicts), ("entropy", entropy), ("cold", cold), ("ahead", ahead), ("disk", disk)):
        if kinds[name]:
            fn(kinds[name])


if __name__ == "__main__":
    main()
