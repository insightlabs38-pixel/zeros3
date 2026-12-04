from pathlib import Path
from statistics import median
import csv,sys
data={}
for f in Path('writer-raw').glob('*-[123]-*.log'):
    family,rep,arm=f.stem.rsplit('-',2)
    lines=f.read_text().splitlines()
    assert 'PASS' in lines
    cell=next(s.split(',') for s in lines if s.startswith('CELL,'))
    mem=next(s.split(',') for s in lines if s.startswith('MEM,client,'))
    p95=next(s.split(',')[1] for s in lines if s.startswith('P95,'))
    data[family,int(rep),arm]=(cell[4:-2],tuple(map(int,(mem[2],mem[9],cell[-1],p95))))
assert len(data)==18
o=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
o.writerow('family pairs selected_bytes writer_bytes alloc_pct RSS_pct p50_pct p95_pct'.split())
for family in sorted({k[0] for k in data}):
    b=[data[family,r,'selected'] for r in range(1,4)]
    a=[data[family,r,'writer'] for r in range(1,4)]
    assert all(x[0]==y[0] for x,y in zip(a,b))
    o.writerow([family,3,median(x[1][0] for x in b),median(x[1][0] for x in a),
        *[round(median((x[1][k]/y[1][k]-1)*100 for x,y in zip(a,b)),2) for k in range(4)]])
