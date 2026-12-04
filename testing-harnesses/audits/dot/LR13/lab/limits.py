from pathlib import Path
from statistics import median
import csv,sys
out=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
out.writerow('client_limit family arm reps p50_ns p95_ns client_GC client_end_RSS client_peak_RSS client_alloc p95_delta_pair_pct client_end_RSS_delta_pair_pct'.split())
d={}
for p in Path('limits').glob('*.log'):
    limit,fam,r,arm=p.stem.split('.')
    lines=p.read_text().splitlines()
    assert 'PASS' in lines and 'FAIL' not in lines,p
    row=next(s.split(',') for s in lines if s.startswith('MEM,client,'))
    cell=next(s.split(',') for s in lines if s.startswith('CELL,'))
    p95=next(s.split(',')[1] for s in lines if s.startswith('P95,'))
    d[limit,fam,arm,int(r)]=list(map(int,(cell[-1],p95,row[4],row[9],row[11],row[2])))
assert len(d)==48
for l,f in sorted({k[:2] for k in d}):
    for a in ['stock','stock-small','selected','selected-small']:
        vals=[d[l,f,a,r] for r in (0,1)]
        ref='selected' if a=='selected-small' else 'stock'
        deltas=[round(median(100*(d[l,f,a,r][i]/d[l,f,ref,r][i]-1) for r in (0,1)),2) for i in (1,3)]
        out.writerow([l,f,a,2,*[int(median(x)) for x in zip(*vals)],*deltas])
