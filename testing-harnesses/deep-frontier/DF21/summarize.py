#!/usr/bin/env python3
"""Summarize DF21 lifecycle lanes (TestDF20Lifecycle rows with DF21 topology).

usage: summarize.py OUT.jsonl [OUT.jsonl...]

One row per lane (set/policy/place): lifecycle write amplification
(physical write_bytes - cancelled over logical), final, mean and peak
allocation while histories arrive, background CPU, dead bytes and pack
utilization at the end, read amplification and physical reads per logical
request by kind, and the lifecycle as object-store operations.
"""
import json
import sys
from collections import defaultdict


def main():
    phases = defaultdict(list)
    life, topo = {}, {}
    for path in sys.argv[1:]:
        for line in open(path):
            row = json.loads(line)
            label = "%s/%s/%s" % (row.get("set"), row.get("policy"), row.get("place"))
            kind = row.get("kind")
            if kind == "DF20_PHASE":
                phases[label].append(row)
            elif kind == "DF20_LIFECYCLE":
                life[label] = row
            elif kind == "DF21_TOPOLOGY":
                topo[label] = row
    print("lane | WA  final-MiB  mean/peak-MiB  bg-CPU-s | dead-MiB  util-q(0-25,25-50,50-75,75-99,full)  packs  p50-pack-KiB"
          " | whole: reads/req files/req amp | range64k: reads/req amp | PUTreq DELETEs objects <128K IA-bill/actual")
    for label in sorted(life):
        L, T, P = life[label], topo.get(label, {}), phases[label]
        allocs = [p["alloc"] for p in P if p["phase"] != "restart"]
        # time-weighted storage while histories arrive: the last row of each epoch
        last = {}
        for p in P:
            last[p["epoch"]] = p["alloc"]
        arriving = [v for e, v in sorted(last.items())][:-1] or allocs
        bg = sum(p["cpu_ns"] for p in P if p["phase"] != "put") / 1e9
        t = T.get("topology", {})
        reads = T.get("reads", {})
        ops = defaultdict(int)
        lastops = None
        for p in P:
            o = p.get("object_ops")
            if o:
                ops["put"] += o["PutRequests"]
                ops["del"] += o["Deletes"]
                lastops = o
        w, r64 = reads.get("whole", {}), reads.get("range64k", {})
        print("%s | %.2f  %.2f  %.2f/%.2f  %.0f | %.2f  %s  %s  %s | %.1f %.1f %.2f | %.1f %.2f | %d %d %s %s %s" % (
            label, L["write_amp"], L["alloc"] / 2**20, sum(arriving) / len(arriving) / 2**20, max(arriving) / 2**20,
            bg, t.get("dead_bytes", 0) / 2**20, t.get("utilization_quartiles_then_full"), t.get("packs"),
            t.get("pack_size", {}).get("p50", 0) // 1024,
            w.get("reads_per_request", 0), w.get("files_per_request", 0), w.get("read_amplification", 0),
            r64.get("reads_per_request", 0), r64.get("read_amplification", 0),
            ops["put"], ops["del"], lastops and lastops["Objects"], lastops and lastops["Under128K"],
            lastops and "%.2f" % (lastops["IABillableBytes"] / max(1, lastops["ObjectBytes"]))))
    for label in sorted(topo):
        t = topo[label]["topology"]
        cls = t.get("classes", {})
        print("\n%s allocation by class (files, size MiB, alloc MiB, files<4K):" % label)
        for c in sorted(cls):
            a = cls[c]
            print("  %-12s %6d %9.2f %9.2f %6d" % (c, a["files"], a["size"] / 2**20, a["alloc"] / 2**20, a["files_under_4k"]))
        print("  pack framing %.2f MiB (records %d), fixed %.3f MiB, payload stored %.2f MiB, logical %.2f MiB" % (
            t["record_framing"] / 2**20, t["records"], t["pack_fixed"] / 2**20, t["payload_stored"] / 2**20,
            t["payload_logical"] / 2**20))


if __name__ == "__main__":
    main()
