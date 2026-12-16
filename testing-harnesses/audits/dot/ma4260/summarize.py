import collections, re, statistics, sys
rows=collections.defaultdict(dict)
for l in open(sys.argv[1]):
    if 'MA4260 trial ' not in l: continue
    d=dict(re.findall(r'(\w+)=(\w+)',l))
    k=tuple(d[x] for x in ('fixture','n','live','temp','budget'))
    arm,r=int(d['arm']),int(d['round'])
    if (arm,r) in rows[k]: raise ValueError((k,arm,r))
    rows[k][arm,r]=list(map(int,(d['alloc'],d['ns'])))
assert len(rows)==80
out=collections.defaultdict(list)
rounds=len(next(iter(rows.values())))//2
for k,v in sorted(rows.items()):
    assert len(v)==2*rounds
    stock=[v[0,r] for r in range(rounds)]
    mask=[v[1,r] for r in range(rounds)]
    A=[statistics.median(x) for x in zip(*stock)]
    B=[statistics.median(x) for x in zip(*mask)]
    wins=[sum(x[j]>y[j] for x,y in zip(stock,mask)) for j in range(2)]
    print(*k,*map(round,A+B), *wins)
    out[k[0],k[3]].append((1-B[0]/A[0],B[1]/A[1],wins[1]))
for k,l in sorted(out.items()):
    alloc,time,w=zip(*l)
    print('aggregate',*k,'alloc saved',f'{min(alloc):.1%}',f'{max(alloc):.1%}',
          'elapsed ratio',f'{min(time):.3f}',f'{statistics.median(time):.3f}',f'{max(time):.3f}',
          'cells faster',sum(x<1 for x in time),'pairs faster',sum(w))
