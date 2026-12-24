"""Median of process syscalls per primary operation. Includes the endpoint and side-client mix."""
import sys,statistics,collections
rows=collections.defaultdict(list)
for line in open(sys.argv[1]):
    r=dict(p.split('=',1) for p in line.split() if '=' in p)
    if line.startswith('arm='): a=r
    if line.startswith('case='):
        n=int(r['case'].split('/')[-1])
        rows[a['set'],r['case'],a['arm']].append([int(r[f])/n for f in ('syscr','syscw','diskR','diskW')])
print('set case arm runs reads writes diskR diskW')
for k,g in sorted(rows.items()):
    print(*k,len(g),*(f"{statistics.median(x):.2f}" for x in zip(*g)))
