import pathlib, sys, collections, statistics
p=pathlib.Path(sys.argv[1])
keys='cpuNS wallNS allocB allocs'.split()
arms={}
for a in ('base','native','alias'):
    arms[a]=collections.defaultdict(list)
    for l in (p/(a+'.log')).read_text().splitlines():
        if ' MA591 n=' not in l: continue
        v=dict(x.split('=',1) for x in l.split(' MA591 ',1)[1].split())
        arms[a][(int(v['n']),v['phase'])].append(v)
assert len(arms['base'])==7 and all(arms[a].keys()==arms['base'].keys() for a in arms)
print('packs\tphase\tmetric\tbaseValue\tnativeValue\taliasValue\tnativeVsMid\tbaseVsAlias')
for k in sorted(arms['base']):
    assert all(len(arms[a][k])==12 for a in arms)
    for field in ('builds','objects','checks'):
        assert len({r[field] for a in arms for r in arms[a][k]})==1,(k,field)
    for field in keys:
        b,n,a=[statistics.median(int(r[field]) for r in arms[x][k]) for x in arms]
        print(*k,field,b,n,a,round(n/((b+a)/2),5) if b+a else '',round(b/a,5) if a else '',sep='\t')
