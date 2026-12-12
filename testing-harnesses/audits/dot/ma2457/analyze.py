import collections,csv,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
g=collections.defaultdict(dict)
for l in p.read_text().splitlines():
    if 'MA2457 row ' not in l:continue
    d=dict(x.split('=') for x in l.split('MA2457 row ',1)[1].split())
    a,k=d['shape'],(int(d['rep']),int(d['mode']))
    assert k not in g[a]
    g[a][k]=d
assert set(g)=={'shared','distinct'}
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('shape','metric','stock_a','stock_aa','selected_b','paired_aa_over_a','paired_b_over_a','paired_b_over_aa'))
for a,r in sorted(g.items()):
    assert set(r)=={(i,m) for i in range(3) for m in (0,1,2)}
    for k in ('total_ns','rep_ns','allocated'):
        s,aa,b=([int(r[i,v][k]) for i in range(3)] for v in (0,1,2))
        med=lambda n,d: round(statistics.median(x/max(y,1) for x,y in zip(n,d)),6)
        w.writerow((a,k,*map(statistics.median,(s,aa,b)),med(aa,s),med(b,s),med(b,aa)))
