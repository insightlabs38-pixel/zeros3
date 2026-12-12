import collections,csv,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
g=collections.defaultdict(dict)
for l in p.read_text().splitlines():
    if 'MA2448 row ' not in l:continue
    d=dict(x.split('=') for x in l.split('MA2448 row ',1)[1].split())
    a,k=d['lane'],(int(d['rep']),d['bounded']=='true')
    assert k not in g[a]
    g[a][k]=d
assert set(g)=={"dense","unique"}
w=csv.writer(sys.stdout,lineterminator='\n')
fields=['hold_p50','hold_p95','acquire_p95','acquire_p99','long','dispatch_p95','scheduled_p99','list_p95']
w.writerow(('lane','metric','stock_median','bounded_median','paired_median_ratio','bounded_lower_pairs'))
for a,r in sorted(g.items()):
    assert set(r)=={(i,v) for i in range(5) for v in (False,True)}
    for k in fields:
        s,b=([int(r[i,v][k]) for i in range(5)] for v in (False,True))
        w.writerow((a,k,statistics.median(s),statistics.median(b),
                    round(statistics.median(y/max(x,1) for x,y in zip(s,b)),4),
                    sum(y<x for x,y in zip(s,b))))
