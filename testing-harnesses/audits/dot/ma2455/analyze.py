import collections,csv,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
g=collections.defaultdict(dict)
for l in p.read_text().splitlines():
    if 'MA2455 row ' not in l:continue
    d=dict(x.split('=') for x in l.split('MA2455 row ',1)[1].split())
    a,k=int(d['roots']),(int(d['rep']),d['stock']=='true')
    assert k not in g[a]
    g[a][k]=d
assert set(g)=={0,12}
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('roots','metric','stock_median','selected_median','paired_median_ratio','selected_lower_pairs'))
for a,r in sorted(g.items()):
    assert set(r)=={(i,m) for i in range(4) for m in (False,True)}
    for k in ('total_ns','rep_ns','allocated'):
        s,b=([int(r[i,v][k]) for i in range(4)] for v in (True,False))
        w.writerow((a,k,statistics.median(s),statistics.median(b),round(statistics.median(y/max(x,1) for x,y in zip(s,b)),6),sum(y<x for x,y in zip(s,b))))
