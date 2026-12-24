#!/usr/bin/env python3
"""summary.py raw/holdout.txt: medians per set, phase and arm; ratios of new and of the pin's second copy to the pin."""
import re, sys, statistics as st, collections
D = collections.defaultdict(list); seen = collections.Counter()
for l in open(sys.argv[1]):
    m = re.match(r'(\S+) r(\d+) (\S+) real ph=(\S+) (.*)', l)
    if not m:
        print('??', l.strip()); continue
    s, r, arm, ph, rest = m.groups()
    seen[(s, r, arm, ph)] += 1
    k = f"{ph}{'2' if seen[(s, r, arm, 'update')] else ''}"
    for f in rest.split():
        n, v = f.split('=')
        D[(s, k, n, arm)].append(float(v))
only = ['open_ms', 'open_cpu_ms', 'heap_mb', 'rss_mb', 'hwm_mb', 'put_s', 'put_cpu_s', 'maint_s', 'maint_cpu_s', 'p50_us', 'p99_us', 'alloc_mb', 'loc_alloc_mb', 'resident', 'run_rows', 'runs', 'wrong']
done = set()
for (s, k, n, arm) in list(D):
    if (s, k, n) in done or n not in only: continue
    done.add((s, k, n))
    p, a, w = (st.median(D[(s, k, n, x)]) if D[(s, k, n, x)] else float('nan') for x in ('pin', 'aa', 'new'))
    if n in ('open_ms', 'open_cpu_ms') and k not in ('open', 'cold', 'open2', 'cold2'): continue
    if n in ('alloc_mb', 'loc_alloc_mb', 'resident', 'run_rows', 'runs') and k not in ('put', 'open', 'update2', 'open2'): continue
    q = lambda x: f'{x/p:5.2f}' if p else '    -'
    print(f'{s:6} {k:8} {n:13} pin {p:11.2f}  aa {q(a)}  new {w:11.2f} {q(w)}')
