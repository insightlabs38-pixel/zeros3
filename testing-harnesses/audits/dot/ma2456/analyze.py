import collections,csv,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/focus.log'
g=collections.defaultdict(dict)
for l in p.read_text().splitlines():
    if 'MA2456 row ' not in l:continue
    d=dict(x.split('=') for x in l.split('MA2456 row ',1)[1].split())
    a,k=d['lane'],(int(d['rep']),d['object']=='true')
    assert k not in g[a]
    g[a][k]=d
assert set(g)=={'adjacent','one','foreign'}
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('lane','metric','stock_median','coalesced_median','paired_equal','coalesced_lower'))
for a,r in sorted(g.items()):
    assert set(r)=={(i,m) for i in range(4) for m in (False,True)}
    for k in ('pregets','prebytes','gets','bytes'):
        s,b=([int(r[i,v][k]) for i in range(4)] for v in (False,True))
        w.writerow((a,k,statistics.median(s),statistics.median(b),sum(x==y for x,y in zip(s,b)),sum(y<x for x,y in zip(s,b))))
