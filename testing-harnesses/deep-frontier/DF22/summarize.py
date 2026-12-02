#!/usr/bin/env python3
"""Summarize DF22 receipts (JSON lines) into the tables of README.md."""
import json
import sys
from collections import defaultdict


def load(paths):
    rows = []
    for p in paths:
        with open(p) as f:
            rows += [json.loads(l) for l in f if l.strip()]
    return rows


def reads(rows):
    print("set config net op | n p50 p95 p99 ms | GETs/op overfetch MB/s | hits misses cpu_ms alloc_MB")
    for r in rows:
        if not r["Cell"].startswith("read/"):
            continue
        print(f"{r['Set']:9} {r['Config']:9} {r['RTTms']:>3}ms/{r['Mbit']:<4} {r['Op']:5} | {r['N']:4} "
              f"{r['P50ms']:7.1f} {r['P95ms']:7.1f} {r['P99ms']:7.1f} | {r['GetsPerOp']:6.2f} {r['Overfetch']:6.2f} "
              f"{r['MBps']:6.2f} | {r['PageHits']:6} {r['PageMisses']:6} {r['CPUms']:6} {r['AllocMB']:6.0f}")


def opens(rows):
    print("packs rtt | local_ms stub_ms stub_req | naive_ms naive_req naive_bytes | stub_alloc remote_bytes")
    for r in rows:
        if r["Cell"].startswith("open/"):
            print(f"{r['Packs']:5} {r['RTTms']:3} | {r['LocalMs']:7.1f} {r['StubMs']:7.1f} {r['StubRequests']:4} | "
                  f"{r['NaiveMs']:8.1f} {r['NaiveRequests']:5} {r['NaiveBytes']:10} | {r['StubAllocated']:9} {r['RemotePackBytes']:11}")


def sizing(rows):
    print("set policy | packs <1MiB | objects bundles writeamp | read_gets read_ms | deleted objects_after dead_bytes live_bytes")
    for r in rows:
        if r["Cell"].startswith("sizing/"):
            o = r["Offload"]
            print(f"{r['Set']:7} {r['Policy']:9} | {r['Packs']:4} {r['PacksUnder1MiB']:4} | {o['objects']:4} {o['bundles']:4} "
                  f"{r['WriteAmp']:5.2f} | {r['ReadGets']:5} {r['ReadWallMs']:6} | {r['DeletedObjects']:4} "
                  f"{r['RemoteObjectsAfter']:4} {r['DeadRemoteBytes']:10} {r['LivePackBytesAfter']:11}")


def repl(rows):
    groups = defaultdict(dict)
    for r in rows:
        if r["Cell"].startswith("repl/"):
            groups[(r["Objects"], r["Scenario"], r["RTTms"], r["Mbit"])][r["Lane"]] = r
    print("n scenario rtt | lane: wall_ms requests uploaded")
    for k in sorted(groups, key=lambda k: (k[0], k[2], k[1])):
        cells = " | ".join(f"{lane}: {v['WallMs']:8.1f} {v['Requests']:5} {v['UploadedBytes']:8}"
                           for lane, v in sorted(groups[k].items()))
        print(f"{k[0]} {k[1]:9} {k[2]:3}ms | {cells}")


if __name__ == "__main__":
    rows = load(sys.argv[1:])
    for f in (opens, reads, sizing, repl):
        f(rows)
        print()
