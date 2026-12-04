from pathlib import Path
from statistics import median
import csv,sys
records={}
for f in Path('confirm').glob('*.log'):
    limit,fam,rep,arm=f.stem.split('.')
    lines=f.read_text().splitlines();assert 'PASS' in lines,f
    v=next(s.split(',') for s in lines if s.startswith('MEM,client,'))
    c=next(s.split(',') for s in lines if s.startswith('CELL,'))
    p=next(s.split(',')[1] for s in lines if s.startswith('P95,'))
    records[limit,fam,rep,arm]=tuple(map(int,(p,v[9],v[4],c[-1],v[2]))),c[4:-2]
assert len(records)==60
o=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
o.writerow('client_limit family reps p50_delta_pct p95_delta_pct RSS_delta_pct baseline_GC tiny_GC baseline_alloc tiny_alloc'.split())
for l,f in sorted({k[:2] for k in records}):
    b=[records[l,f,str(i),'selected'] for i in range(5)]
    a=[records[l,f,str(i),'selected-small'] for i in range(5)]
    assert all(x[1]==y[1] for x,y in zip(a,b))
    delta=[round(median(100*(x[0][k]/y[0][k]-1) for x,y in zip(a,b)),2) for k in (3,0,1)]
    o.writerow([l,f,5,*delta,median(v[0][2] for v in b),median(v[0][2] for v in a),median(v[0][4] for v in b),median(v[0][4] for v in a)])
