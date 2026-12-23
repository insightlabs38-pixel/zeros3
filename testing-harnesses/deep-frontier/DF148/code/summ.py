#!/usr/bin/env python3
"""Medians (range) per workload and arm of the lab's JSON lines. usage: summ.py hold.jsonl"""
import json, sys, statistics as st, collections
d = collections.defaultdict(list)
for l in open(sys.argv[1]):
    r = json.loads(l); d[r['workload'], r['tag']].append(r)
def m(rs, f, div=1, p=1):
    x = [f(r) / div for r in rs if f(r) is not None]
    if not x: return '-'
    a = f'{st.median(x):.{p}f}'
    return a if min(x) == max(x) or p > 1 else f'{a} ({min(x):.{p}f}-{max(x):.{p}f})'
print('| workload | arm | n | import CPU ms / MB | commit CPU ms | commit wall ms | wall p95 | map MB | end MB | settled MB | head only MB | compacted | cold p50 / p95 ms | warm p50 / p95 | RSS MB | exact |')
print('|' + '---|' * 16)
for (w, a), rs in sorted(d.items()):
    node = lambda r: (r.get('arm_stats') or {}).get('commits', {}).get('node_bytes') if isinstance(r.get('arm_stats'), dict) and 'commits' in r['arm_stats'] else None
    print(f"| {w} | {a} | {len(rs)} | {m(rs, lambda r: r['import_cpu_ms'], 1, 0)} / {m(rs, lambda r: r['import_alloc'], 1e6)} | {m(rs, lambda r: r['commit_cpu_ms_total'], 1, 0)} | "
          f"{m(rs, lambda r: r['commit_wall_ms_total'], 1, 0)} | {m(rs, lambda r: r['commit_wall_ms_p95'], 1, 2)} | {m(rs, node, 1e6, 2)} | {m(rs, lambda r: r['end_alloc'], 1e6)} | {m(rs, lambda r: r['settled_alloc'], 1e6)} | "
          f"{m(rs, lambda r: r.get('head_alloc'), 1e6)} | {m(rs, lambda r: r.get('compact_alloc'), 1e6)} | {m(rs, lambda r: r['read_head_cold_p50_ms'], 1, 3)} / {m(rs, lambda r: r['read_head_cold_p95_ms'], 1, 3)} | "
          f"{m(rs, lambda r: r['read_head_warm_p50_ms'], 1, 3)} / {m(rs, lambda r: r['read_head_warm_p95_ms'], 1, 3)} | {m(rs, lambda r: r['rss_hwm'], 1 << 20, 0)} | {sum(r['exact_gens'] for r in rs)}/{sum(r['gens'] for r in rs)}{'' if all(r['settled_verify_deep_ok'] for r in rs) else ' VERIFY FAILED'} |")
