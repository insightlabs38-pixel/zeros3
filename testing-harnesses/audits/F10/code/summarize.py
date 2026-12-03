#!/usr/bin/env python3
"""Summarize F10 lifecycle lanes (code/zeros3_f10_lifecycle_linux_test.go rows).

usage: summarize.py LANE.jsonl [LANE.jsonl ...]

Per lane: per-epoch optimize CPU, plan-cache hit/miss/skip/evict counts, cache
bytes used vs unused by the pass, and the end ledger (authoritative vs cache
allocation, net write amplification, write attribution by phase).
"""
import json, sys
from collections import defaultdict


def mb(x):
    return f"{x / 1e6:.2f}"


def lane(path):
    rows = [json.loads(l) for l in open(path)]
    ph = [r for r in rows if r["kind"] == "F10_PHASE"]
    end = [r for r in rows if r["kind"] == "F10_END"]
    print(f"== {path}")
    print(" ep exe phase                       cpu_s  enc  F_hit/miss  P_hit/miss  written_MB skipped evicted cache_MB used_MB unused_MB  write_MB")
    for r in ph:
        if not r["phase"].startswith("optimize"):
            continue
        rep = r["report"]
        u = rep.get("reuse") or {}
        cu = r.get("cache_use") or {}
        print(f" {r['epoch']:2} {r['exe']:3} {r['phase']:26} {r['cpu_ns']/1e9:6.1f} {rep.get('encodes',0):4} "
              f"{u.get('feature_hits',0):4}/{u.get('feature_misses',0):<4} {u.get('option_hits',0):4}/{u.get('option_misses',0):<4} "
              f"{mb(u.get('written_bytes',0)):>9} {u.get('skipped',0):7} {u.get('evicted',0):7} {mb(u.get('bytes',0)):>8} "
              f"{mb(cu.get('used_bytes',0)):>7} {mb(cu.get('unused_bytes',0)):>8} {mb(r['io']['write_bytes']-r['io']['cancelled_write_bytes']):>8}")
    by = defaultdict(lambda: [0, 0, 0])
    for r in ph:
        k = r["phase"].split("-")[0]
        by[k][0] += r["io"]["write_bytes"] - r["io"]["cancelled_write_bytes"]
        by[k][1] += r["cpu_ns"]
        by[k][2] += r["io"]["rchar"]
    print("  by phase: " + ", ".join(f"{k} write {mb(v[0])} MB cpu {v[1]/1e9:.1f} s rchar {mb(v[2])} MB" for k, v in sorted(by.items())))
    for e in end:
        led = e["ledger"]
        print(f"  END logical {mb(e['logical_in'])} MB, retained {e['retained_versions']}, alloc all {mb(e['alloc_all'])} = authoritative {mb(e['alloc_authoritative'])} + caches {mb(e['alloc_caches'])} MB")
        print(f"      net write amp {e['net_write_amp']:.3f}, cpu {e['cpu_ns']/1e9:.1f} s (optimize {e['optimize_cpu_ns']/1e9:.1f} s), vm_hwm {e['vm_hwm']>>20} MiB")
        print("      ledger: " + ", ".join(f"{k} {mb(v['blocks'])}MB/{v['files']}f" for k, v in sorted(led.items())))
    # Peak footprint over the run (any phase).
    peak = max(ph, key=lambda r: sum(v["blocks"] for v in r["ledger"].values()))
    print(f"  peak alloc {mb(sum(v['blocks'] for v in peak['ledger'].values()))} MB at epoch {peak['epoch']} {peak['phase']}; "
          f"plan-cache there {mb(peak['ledger'].get('plan-cache', {}).get('blocks', 0))} MB")


for p in sys.argv[1:]:
    lane(p)
