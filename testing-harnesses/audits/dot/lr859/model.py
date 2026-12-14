#!/usr/bin/env python3
"""Equal-total-byte physical scrub ordering screen; no store or corruption."""
import hashlib
import json
import random
import statistics
from collections import defaultdict, deque

rng = random.Random(859)
KiB = 1024
MiB = KiB * KiB

def build(sizes):
    return [(g, j, (1 + rng.randrange(13)) * MiB, hashlib.sha256(f'{g}/{j}'.encode()).digest())
            for g, count in enumerate(sizes) for j in range(count)]

def layouts(rows):
    tiers = defaultdict(list)
    for r in rows:
        tiers[r[0]].append(r)
    for entries in tiers.values():
        entries.sort(key=lambda x: x[3])
    stock = [r for g in sorted(tiers) for r in tiers[g]]
    # Round robin by bytes charged, not requests. Larger packs do not
    # receive a free extra turn. Ties use the existing tier order.
    q = {g: deque(items) for g, items in tiers.items()}
    written = {g: 0 for g in q}
    alt = []
    while q:
        g = min(q, key=lambda g: (written[g], g))
        x = q[g].popleft()
        alt.append(x)
        written[g] += x[2]
        if not q[g]:
            del q[g]
    return stock, alt

def finish_times(layout):
    times, total = {}, 0
    for g, j, wire, _ in layout:
        total += wire
        times[g,j] = total
    return total, times

def wait(times, cycle, start, items):
    # Verification completes at the end of a whole pack. A fault
    # occurring during a pass of that pack is not guaranteed to be seen.
    # This uses the scheduled completion as a simple detection proxy.
    return min((times[p]-start) % cycle for p in items)

def summarize(points, total):
    return { 'median_pct_epoch': round(100 * statistics.median(points) / total,2),
             'p95_pct_epoch': round(100 * sorted(points)[int(len(points)*.95)] / total,2),
             'undet_at_quarter_pct': round(100 * sum(x>total/4 for x in points)/len(points),2) }

out = {}
for tag, counts in [('balanced',(320,320,320)),('skewed',(48,192,720))]:
    rows = build(counts)
    a,b = layouts(rows)
    nt,t0=finish_times(a)
    mt,t1=finish_times(b)
    assert nt==mt and len(t0)==len(t1)==sum(counts) and set(t0)==set(t1)
    for case in ('single','local4','cold_local4','cross_tier'):
        w0,w1=[],[]
        for _ in range(20000):
            start=rng.randrange(nt)
            g=rng.randrange(len(counts))
            if case=='cold_local4':
                g=len(counts)-1
            if case=='single':
                key=rng.choice(rows)
                items=[key[:2]]
            elif case=='cross_tier':
                items=[(t,rng.randrange(n)) for t,n in enumerate(counts)]
            else:
                x=rng.randrange(counts[g]-3)
                items=[(g,i) for i in range(x,x+4)]
            w0.append(wait(t0,nt,start,items))
            w1.append(wait(t1,nt,start,items))
        out[tag,case]={'tier_digest_order':summarize(w0,nt),'byte_fair_tiers':summarize(w1,nt)}
print(json.dumps({':'.join(k):v for k,v in out.items()},indent=2))
