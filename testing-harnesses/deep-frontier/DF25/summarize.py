#!/usr/bin/env python3
"""Tables of the DF25 receipts: cold allocation per lane (cold-*.txt) and optimize cost (lanes-*.jsonl).
usage: python3 -I summarize.py raw/cold-dev3.txt raw/lanes-dev3.jsonl raw/cold-hold.txt raw/lanes-hold.jsonl"""
import json, re, sys
from collections import defaultdict
cold, cost = defaultdict(dict), defaultdict(dict)
for f in sys.argv[1:]:
    for line in open(f):
        if f.endswith('.txt'):
            m = re.match(r'(?:\S*/)?([\w-]+)/([\w-]+) cold_alloc=(\d+) .*verify=(\w+)', line)
            if m:
                cold[m[1]][m[2]] = (int(m[3]), m[4])
        else:
            r = json.loads(line)
            if r.get('kind') == 'lane' and r['lane'] != 'cdc':
                cost[r['family']][r['lane']] = (r['migrate_cpu_s'], r['migrate_rss_mib'], r['verify_ok'])
pct = lambda a, b: f"{100 * (a / b - 1):+.1f}%"
print("| family | CDC | exact mixed | residual mixed | exact archive | residual archive | structural archive | CPU mixed | CPU archive |")
print("|---|---:|---:|---:|---:|---:|---:|---:|---:|")
for fam in cold:
    c, k = cold[fam], cost.get(fam, {})
    mb = lambda l: c[l][0] / 1e6 if l in c else float('nan')
    cpu = lambda a, b: f"{k[a][0] / max(k[b][0], 1e-9):.2f}x" if a in k and b in k else "-"
    print(f"| {fam} | {mb('cdc'):.3f} | {mb('ex-mixed'):.3f} | {mb('def-mixed'):.3f} ({pct(mb('def-mixed'), mb('ex-mixed'))}) | {mb('ex-archive'):.3f} | "
          f"{mb('def-archive'):.3f} ({pct(mb('def-archive'), mb('ex-archive'))}) | {mb('st-archive'):.3f} | {cpu('def-mixed', 'ex-mixed')} | {cpu('def-archive', 'ex-archive')} |")
bad = [(f, l) for f in cold for l, (_, v) in cold[f].items() if v != 'ok'] + [(f, l) for f in cost for l, x in cost[f].items() if not x[2]]
print("\nverify failures:", bad or "none")
