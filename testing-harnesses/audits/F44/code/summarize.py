#!/usr/bin/env python3
"""F44 summary of TestF44Store output (post-freeze reporting helper; it only parses F44ROW lines, measures nothing).

usage: summarize.py STORE_OUT.txt [--ideal BYTES]
Per set/arm: alloc_final (and ratio to ideal unique bytes when given), record codecs, median whole/prefix MB/s and
4 KiB interior latency over reps, ratio of median whole MB/s to the set's first arm, verify result.
"""
import argparse, re, statistics as st
from collections import defaultdict, OrderedDict


def kv(fields):
    out = {}
    for f in fields:
        if "=" in f:
            k, v = f.split("=", 1)
            out[k] = v
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("out")
    ap.add_argument("--ideal", type=float, default=0)
    a = ap.parse_args()
    builds, reads, ver = OrderedDict(), defaultdict(list), {}
    for line in open(a.out):
        if not line.startswith("F44ROW"):
            continue
        f = line.rstrip("\n").split("\t")
        if len(f) < 6:
            continue
        kind, tag, s, arm = f[1], f[2], f[3], f[4]
        if kind == "build":
            builds[(tag, s, arm)] = kv(f[5:])
        elif kind == "read":
            reads[(tag, s, arm)].append(kv(f[5:]))
        elif kind == "verify":
            ver[(tag, s, arm)] = f[5]
    first = {}
    for (tag, s, arm), b in builds.items():
        first.setdefault((tag, s), arm)
    print("tag\tset\tarm\talloc_final_MB\tx_ideal\tcodecs\twhole_MBps_med\tprefix_MBps_med\tr4k_us_med\twhole_vs_first\tAA_whole_MBps\tverify")
    for (tag, s, arm), b in builds.items():
        r = reads.get((tag, s, arm), [])
        med = lambda k: st.median(float(x[k]) for x in r) if r else float("nan")
        f0 = reads.get((tag, s, first[(tag, s)]), [])
        w0 = st.median(float(x["whole_MBps"]) for x in f0) if f0 else float("nan")
        aa = reads.get((tag, s, arm + "#AA"), [])
        aas = ",".join(x["whole_MBps"] for x in aa) or "-"
        alloc = float(b["alloc_final"])
        xi = f"{alloc / a.ideal:.3f}" if a.ideal else "-"
        codecs = b.get("records", "-") + (" stored=" + b["stored"] if "stored" in b else "")
        print(f"{tag}\t{s}\t{arm}\t{alloc/1e6:.1f}\t{xi}\t{codecs}\t{med('whole_MBps'):.0f}\t{med('prefix_MBps'):.0f}\t"
              f"{med('r4k_mean_us'):.0f}\t{med('whole_MBps')/w0:.2f}\t{aas}\t{ver.get((tag, s, arm), '-')}")


if __name__ == "__main__":
    main()
