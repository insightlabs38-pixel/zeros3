#!/usr/bin/env python3
"""DF21 remote layout model: what the traced local layouts would cost on
S3-compatible object storage, an HDD and an SSD.

This is a bounded request-cost MODEL, not a remote measurement: ZeroS3 has
no remote pack backend (DF19, DF22). Inputs are measured: the physical reads
(file, offset, length) every logical GET made, traced with strace in
TestDF21ReadPanel, and the per-phase file creations and removals of the
lifecycle (object_ops in DF20_PHASE rows). The model maps each file to one
object, each physical read to one ranged GET (S3 serves one range per GET;
multi-range requests are not supported), and charges first-byte latency,
per-connection bandwidth and request prices. Coalescing merges reads of one
object whose gap is at most G bytes into one GET that also transfers the gap.

usage: remote_model.py TRACE.jsonl PHASES.jsonl > model.txt
"""
import json
import math
import sys
from collections import defaultdict

# Parameters (sources in METHOD.md). Latencies in seconds, bandwidth in B/s.
MEDIA = {
    "s3-30ms": dict(first_byte=0.030, bw=85e6, parallel=8),
    "s3-100ms": dict(first_byte=0.100, bw=85e6, parallel=8),
    "hdd": dict(first_byte=0.008, bw=150e6, parallel=1),
    "ssd": dict(first_byte=0.00008, bw=2e9, parallel=32),
}
GET_PRICE = 0.0004 / 1000   # USD per GET (S3 Standard)
PUT_PRICE = 0.005 / 1000    # USD per PUT, COPY, POST, LIST
GAPS = [0, 64 << 10, 1 << 20]


def coalesce(extents, gap):
    out = []
    for e in sorted(extents, key=lambda e: (e["f"], e["o"])):
        if e["o"] < 0:  # read(2): a sequential whole-file read, its own request
            out.append(dict(e))
            continue
        if out and out[-1]["f"] == e["f"] and out[-1]["o"] >= 0 and e["o"] <= out[-1]["o"] + out[-1]["n"] + gap:
            out[-1]["n"] = max(out[-1]["n"], e["o"] + e["n"] - out[-1]["o"])
        else:
            out.append(dict(e))
    return out


def latency(gets, media):
    """One logical request: GETs in waves of `parallel`, each wave paying
    first-byte latency plus its largest transfer."""
    m = MEDIA[media]
    if not gets:
        return 0.0
    sizes = sorted((g["n"] for g in gets), reverse=True)
    waves = [sizes[i:i + m["parallel"]] for i in range(0, len(sizes), m["parallel"])]
    return sum(m["first_byte"] + w[0] / m["bw"] for w in waves)


def pct(xs, q):
    xs = sorted(xs)
    return xs[min(len(xs) - 1, int(q * len(xs)))] if xs else 0.0


def reads(path):
    by = defaultdict(lambda: defaultdict(list))
    for line in open(path):
        row = json.loads(line)
        by[row["label"]][row["req"]["kind"]].append(row["req"])
    print("# reads: per logical request (model)")
    print("label kind requests | gets@gap0 gets@64k gets@1m | xfer-amp@gap0 xfer-amp@1m | "
          "s3-30ms p50/p95 ms (gap 64k) | s3-100ms p95 | hdd p95 | ssd p95 | USD per 1M requests (gap 64k)")
    for label in sorted(by):
        for kind in sorted(by[label]):
            reqs = by[label][kind]
            logical = sum(r["n"] for r in reqs) or 1
            line = [label, kind, str(len(reqs)), "|"]
            per_gap = {}
            for gap in GAPS:
                gets = [coalesce(r.get("extents") or [], gap) for r in reqs]
                per_gap[gap] = gets
                line.append("%.2f" % (sum(len(g) for g in gets) / len(reqs)))
            line.append("|")
            for gap in (0, 1 << 20):
                xfer = sum(e["n"] for g in per_gap[gap] for e in g)
                line.append("%.2f" % (xfer / logical))
            g64 = per_gap[64 << 10]
            lat = {m: [latency(g, m) for g in g64] for m in MEDIA}
            line += ["|", "%.1f/%.1f" % (1e3 * pct(lat["s3-30ms"], .5), 1e3 * pct(lat["s3-30ms"], .95)),
                     "| %.1f" % (1e3 * pct(lat["s3-100ms"], .95)), "| %.1f" % (1e3 * pct(lat["hdd"], .95)),
                     "| %.2f" % (1e3 * pct(lat["ssd"], .95)),
                     "| %.2f" % (1e6 * GET_PRICE * sum(len(g) for g in g64) / len(reqs))]
            print(" ".join(line))


def writes(path):
    by = defaultdict(lambda: dict(puts=0, put_requests=0, put_bytes=0, deletes=0, logical=0, last=None))
    for line in open(path):
        row = json.loads(line)
        if row.get("kind") != "DF20_PHASE" or "object_ops" not in row:
            continue
        label = "%s/%s/%s" % (row["set"], row["policy"], row["place"])
        a, ops = by[label], row["object_ops"]
        a["puts"] += ops["Puts"]
        a["put_requests"] += ops["PutRequests"]
        a["put_bytes"] += ops["PutBytes"]
        a["deletes"] += ops["Deletes"]
        a["logical"] = max(a["logical"], row["logical_in"])
        a["last"] = ops
    print("\n# lifecycle writes as object operations (model: one file = one object)")
    print("label | PUT requests  PUT bytes/logical  DELETEs | final objects  bytes  under-128KiB  IA-billable/actual | USD PUT")
    for label in sorted(by):
        a = by[label]
        last = a["last"]
        if not last:
            continue
        print("%s | %d  %.2f  %d | %d  %d  %d  %.2f | %.4f" % (
            label, a["put_requests"], a["put_bytes"] / max(1, a["logical"]), a["deletes"], last["Objects"],
            last["ObjectBytes"], last["Under128K"], last["IABillableBytes"] / max(1, last["ObjectBytes"]),
            a["put_requests"] * PUT_PRICE))


if __name__ == "__main__":
    reads(sys.argv[1])
    if len(sys.argv) > 2:
        writes(sys.argv[2])
