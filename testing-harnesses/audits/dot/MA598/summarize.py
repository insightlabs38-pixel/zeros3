import pathlib, sys, collections, statistics
p=pathlib.Path(sys.argv[1])
keys='cpuNS wallNS p95NS allocB deltaSampleHeap deltaEndLive'.split()
exact='receipts sources chunkReads sourceBytes root sha xdBytes'.split()
arms={}
for a in ('base','native','alias'):
    arms[a]=collections.defaultdict(list)
    for l in (p/(a+'.log')).read_text().splitlines():
        if ' MA598 base=' not in l: continue
        v=dict(x.split('=',1) for x in l.split(' MA598 ',1)[1].split())
        arms[a][(v['base'],int(v['workers']),int(v['n']))].append(v)
assert len(arms['base'])==9 and all(arms[a].keys()==arms['base'].keys() for a in arms)
print('base\tworkers\tn\tmetric\tbaseValue\tnativeValue\taliasValue\tnativeVsMid\tbaseVsAlias')
for k in sorted(arms['base']):
    assert all(len(arms[a][k])==2 for a in arms)
    for field in exact:
        assert len({r[field] for a in arms for r in arms[a][k]})==1,(k,field)
    for field in keys:
        b,n,a=[statistics.median(int(r[field]) for r in arms[x][k]) for x in arms]
        print(*k,field,b,n,a,round(n/((b+a)/2),5) if b+a and field not in keys[-2:] else '',round(b/a,5) if a and field not in keys[-2:] else '',sep='\t')
