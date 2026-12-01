#!/usr/bin/env python3
"""Summarize DF20 rows (JSONL written through ZEROS3_DF20_OUT, or test logs).

usage: summarize.py phases FILE...      per-phase rows of every lifecycle run
       summarize.py lifecycle FILE...   one line per lifecycle run, with totals per phase class
       summarize.py ingest FILE...      one line per ingest run
"""
import json
import sys
from collections import defaultdict

MIB = 1 << 20


def rows(paths):
    for p in paths:
        for line in open(p):
            line = line.strip()
            if line.startswith("DF20_"):
                line = line.split(" ", 1)[1]
            if line.startswith("{"):
                yield json.loads(line)


def wb(io):
    return io["write_bytes"] - io["cancelled_write_bytes"]


def phases(rs):
    for r in rs:
        if r["kind"] == "DF20_PHASE":
            print(f'{r["set"]:7} {r["policy"]:8} {r["place"]:11} e{r["epoch"]:<3} {r["phase"]:24} wall {r["wall_ns"]/1e9:8.2f}s cpu {r["cpu_ns"]/1e9:8.2f}s '
                  f'written {wb(r["io"])/MIB:9.2f} MiB alloc {r["alloc"]/MIB:8.2f} MiB in {r["logical_in"]/MIB:8.2f} MiB')


def lifecycle(rs):
    acc = defaultdict(lambda: defaultdict(lambda: [0, 0, 0]))
    epoch_alloc = defaultdict(dict)  # allocation after the last phase of each epoch
    order = []
    for r in rs:
        key = (r["set"], r["policy"], r["place"])
        if r["kind"] == "DF20_PHASE":
            if key not in acc:
                order.append(key)
            epoch_alloc[key][r["epoch"]] = r["alloc"]
            cls = r["phase"].split(":")[0]
            a = acc[key][cls]
            a[0] += r["cpu_ns"]
            a[1] += wb(r["io"])
            a[2] += r["wall_ns"]
        elif r["kind"] == "DF20_LIFECYCLE":
            a = acc[key]
            ea = [v for e, v in sorted(epoch_alloc[key].items()) if e < r["epochs"]]
            epoch_alloc.pop(key, None)
            parts = " ".join(f"{c}={v[1]/MIB:.1f}MiB/{v[0]/1e9:.1f}s" for c, v in a.items())
            acc.pop(key)
            print(f'{r["set"]:7} {r["policy"]:8} {r["place"]:11} in={r["logical_in"]/MIB:7.1f}MiB WA={r["write_amp"]:6.3f} '
                  f'alloc={r["alloc"]/MIB:7.2f}MiB mean={sum(ea)/len(ea)/MIB:6.1f} peak={max(ea)/MIB:6.1f} cpu={r["cpu_ns"]/1e9:8.1f}s fg_wall={r["fg_wall_ns"]/1e9:6.2f}s hwm={r["vm_hwm"]/MIB:6.0f}MiB '
                  f'forms={r["forms"]} | {parts}')


def ingest(rs):
    for r in rs:
        if r["kind"] == "DF20_INGEST":
            p = r["p50_p95_p99_ns"]
            print(f'{r["shape"]:8} c{r["clients"]:<3} part={r["part_mib"]:<3} n={r["objects"]:<5} {r["logical"]/MIB:8.1f}MiB '
                  f'{r["mb_per_s"]:7.1f}MB/s cpu/MiB={r["cpu_ns_per_mib"]/1e6:6.2f}ms p50={p[0]/1e6:8.2f}ms p99={p[2]/1e6:8.2f}ms '
                  f'written={wb(r["io"])/MIB:8.1f}MiB syscw={r["io"]["syscw"]} hwm={r["vm_hwm"]/MIB:5.0f}MiB')


if __name__ == "__main__":
    {"phases": phases, "lifecycle": lifecycle, "ingest": ingest}[sys.argv[1]](list(rows(sys.argv[2:])))
