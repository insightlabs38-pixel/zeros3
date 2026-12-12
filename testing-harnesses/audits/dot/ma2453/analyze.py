import csv,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/focus.log'
g={}
for l in p.read_text().splitlines():
    if 'MA2453 row ' not in l:continue
    d=dict(x.split('=') for x in l.split('MA2453 row ',1)[1].split())
    key=int(d['rep']),d['reuse']=='true'
    assert key not in g
    g[key]=d
assert set(g)=={(i,x) for i in range(4) for x in (True,False)}
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('metric','stock_median','reuse_median','paired_ratio','reuse_lower_pairs'))
for field in ['cold_ns','incremental_ns','cold_alloc','incremental_alloc','pages','extents']:
    a,b=([int(g[i,m][field]) for i in range(4)] for m in (False,True))
    w.writerow((field,statistics.median(a),statistics.median(b),
                round(statistics.median(y/max(x,1) for x,y in zip(a,b)),4),
                sum(y<x for x,y in zip(a,b))))
