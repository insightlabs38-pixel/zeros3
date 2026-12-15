#!/usr/bin/env python3
"""MODELLED (not measured): persistent alias/overlay fork vs materialized fork break-even.
Inputs are measured medians from raw/costmap-pin.txt and raw/ho-*.txt; the alias side is a model."""
import re, sys, statistics, collections
def rows(path):
    for line in open(path):
        f = dict(re.findall(r'(\w+)=(\S+)', line))
        if 'phase' in f: yield f
cm = list(rows(sys.argv[1]))
def get(arm, rtt, phase, src=cm):
    return [f for f in src if f['arm'] == arm and f.get('rtt') in (rtt, rtt + 's') and f['phase'] == phase]
fk = get('pin', '0', 'fork')[0]; n = int(fk['n'])
meta = int(fk['dbytes'].lstrip('+')) / n
dele = get('pin', '0', 'fork-delete')[0]; prune = get('pin', '0', 'fork-prune')[0]
delb = (int(dele['dbytes'].lstrip('+')) + int(prune['dbytes'].lstrip('+'))) / n
hb, hf = get('pin', '0', 'head-b')[0], get('pin', '0', 'head-f')[0]
look_us = max(float(hb['wall_ms']), float(hf['wall_ms'])) * 1000 / int(hb['lookups'])
print(f'measured: materialized fork metadata {meta:.0f} B/key, fork delete+prune {delb:.0f} B/key, lookup {look_us:.2f} us (upper of base/fork)')
per = collections.defaultdict(list)
for path in sys.argv[2:]:
    for f in rows(path):
        if f['phase'] == 'fork' and f['arm'] in ('pin', 'cand'):
            per[(f['arm'], int(re.sub(r'\D', '', f['rtt'])))].append((float(f['wall_ms']) / int(f['n']), float(f['cpu_ms']) / int(f['n'])))
print('modelled break-even: overlay lookups per undiverged key before alias costs more than materializing it')
for (arm, rtt), v in sorted(per.items()):
    w = statistics.median(x[0] for x in v); c = statistics.median(x[1] for x in v)
    print(f'  {arm:4s} rtt={rtt:>3d}ms fork wall {w:.3f} ms/key cpu {c:.3f} ms/key -> wall break-even {w*1000/look_us:,.0f} lookups, cpu break-even {c*1000/look_us:,.0f} lookups')
print('modelled metadata: alias fork of N keys with diverged fraction d stores ~C0 + d*N*%.0f B (C0 ~ one journal alias record + origin pin, est. 300 B)' % meta)
for d in (0.01, 0.1, 0.5, 0.9):
    print(f'  d={d:<4} saving vs materialized: {(1-d)*100:.0f}% of fork metadata and of fork-delete work ({(1-d)*delb:.0f} B/key not journaled)')
print('modelled retention cost: the origin pin keeps each source version overwritten or deleted during the fork lifetime (~%.0f B metadata/key + its chunks); materialized forks already pin the chunks they reference.' % meta)
