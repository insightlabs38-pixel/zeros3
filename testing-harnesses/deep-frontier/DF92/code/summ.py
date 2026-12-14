import sys, json, collections, statistics as st
# summ.py FILE: median CPU/wall/alloc per epoch class and arm; ratios cand/base and cand2/cand (A/A).
rows = collections.defaultdict(list)
for l in open(sys.argv[1]):
    arm, rep, js = l.split(' ', 2)
    r = json.loads(js)
    e = r['Epoch'].rstrip('0123456789')
    rows[(e, arm)].append(r)
eps = []
for (e, a) in rows:
    if e not in eps: eps.append(e)
print('%-14s %-5s %9s %9s %9s %6s %6s' % ('epoch', 'arm', 'cpu_ms', 'wall_ms', 'allocMiB', 'n', 'ratio'))
for e in eps:
    med = {}
    for a in ('base', 'cand', 'cand2'):
        rs = rows.get((e, a))
        if not rs: continue
        med[a] = [st.median(x['CPU'] for x in rs), st.median(x['Wall'] for x in rs), st.median(x['AllocMiB'] for x in rs), len(rs)]
    for a, m in med.items():
        ratio = ''
        if a == 'cand' and 'base' in med: ratio = '%.2f' % (m[0] / med['base'][0])
        if a == 'cand2' and 'cand' in med: ratio = 'AA %.2f' % (m[0] / med['cand'][0])
        print('%-14s %-5s %9.1f %9.1f %9.1f %6d %6s' % (e, a, m[0], m[1], m[2], m[3], ratio))
