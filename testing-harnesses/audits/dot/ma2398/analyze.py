import collections, pathlib, statistics, sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
data=collections.defaultdict(dict)
for line in p.read_text().splitlines():
    if not line.startswith('MA2398 rep='):continue
    r=dict(v.split('=',1) for v in line.split()[1:])
    group=data[r['family'],int(r['budget'])]
    key=int(r['rep']),int(r['mode'])
    assert key not in group
    group[key]=r
assert len(data)==10
assert sum(len(x) for x in data.values())==44
print('family,budget,reps,stock_builds,compact_builds,paired_cpu,paired_alloc,paired_peakRSS,paired_pool')
for (f,b),v in sorted(data.items()):
    n=len(v)//2
    assert set(v)=={(r,m) for r in range(n) for m in (0,1)}
    assert len({r['sha'] for r in v.values()})==1
    cpu,alloc,rss,pool=(statistics.median(int(v[j,1][k])/int(v[j,0][k]) for j in range(n)) for k in ('cpu','alloc','peakRSS','pooled'))
    print(f,b,n,v[0,0]['builds'],v[0,1]['builds'],*(f'{x:.4f}' for x in (cpu,alloc,rss,pool)),sep=',')
