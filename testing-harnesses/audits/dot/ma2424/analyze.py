import collections,csv,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
g=collections.defaultdict(dict)
for l in p.read_text().splitlines():
    if 'MA2424 row ' not in l:continue
    d=dict(x.split('=') for x in l.split('MA2424 row ',1)[1].split())
    k=int(d['rep']),d['mode']
    assert k not in g[d['lane']]
    g[d['lane']][k]=d
assert set(g)=={'wide-all','narrow-exact'}
fields=('acquire_p95','acquire_p99','dispatch_p95','scheduled_p99','large','stats_p95','hold_p95')
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('lane','metric','stock_median','hybrid_median','paired_median_ratio','hybrid_lower_pairs'))
for lane,r in sorted(g.items()):
    assert set(r)=={(i,m) for i in range(4) for m in ['stock','hybrid']}
    for f in fields:
        s,h=([int(r[i,m][f]) for i in range(4)] for m in ['stock','hybrid'])
        w.writerow((lane,f,statistics.median(s),statistics.median(h),
                    round(statistics.median(b/max(a,1) for a,b in zip(s,h)),4),
                    sum(b<a for a,b in zip(s,h))))
