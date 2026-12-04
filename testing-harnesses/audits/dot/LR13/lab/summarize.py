from pathlib import Path
from collections import defaultdict
import csv, statistics, sys
where=Path(sys.argv[1])
allowed={'dev'} if len(sys.argv)>2 and sys.argv[2]=='screen' else {'go-1','kube-1','python-1'}
arms=['stock','stock-small','selected','selected-small']
store={}
median=statistics.median
for p in where.glob('*.log'):
    parts=p.stem.split('.')
    if len(parts)!=5:continue
    family,lane,topo,rep,arm=parts
    if family not in allowed:continue
    assert arm in arms
    groups={}
    lines=p.read_text().splitlines()
    assert 'PASS' in lines and 'FAIL' not in lines,p
    for row in csv.reader(lines):
        if not row:continue
        if row[0]=='MEM':
            groups[row[1]]=tuple(map(int,row[2:]))
        if row[0]=='CELL':
            assert row[1:4]==[family,topo,lane]
            cell=tuple(map(int,row[4:]))
        if row[0]=='P95':p95=int(row[1])
    if topo=='shared' and set(groups)=={'client'}: groups={'all':groups['client']}
    assert set(groups)==({'client','source','dest'} if topo=='split' else {'all'})
    live=groups['client' if topo=='split' else 'all']
    store[family,lane,topo,int(rep),arm]=(cell,p95,live,groups)
for k,(cell,p95,live,groups) in store.items():
    assert store[k[:4]+('stock',)][0][:8]==cell[:8],(k,cell)
groups=defaultdict(list)
for (f,l,t,r,a),(cell,p95,live,m) in store.items():
    groups[f,l,t,a].append((cell,p95,live,m,r))
assert len(groups)==(8 if allowed=={'dev'} else 48)
expected=lambda lane:1 if allowed=={'dev'} else 2 if lane=='large' else 3
def cols(c,p,l,stats):
    allsum=[sum(v[i] for v in stats.values()) for i in range(10)]
    return [c[-1],p,c[-2],l[0],l[2],l[7],l[9],allsum[0],allsum[2],allsum[7],allsum[9]]
w=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
w.writerow('family lane topology arm repeats p50_ns p95_ns idle_B client_alloc client_gc client_end_RSS client_HWM combined_alloc combined_gc combined_end_RSS sum_process_HWM'.split())
out=csv.writer(sys.stderr,delimiter='\t',lineterminator='\n')
out.writerow('family lane topology arm reference p50_pct p95_pct client_end_RSS_pct combined_end_RSS_pct client_GC client_GC_reference'.split())
def pct(a,b):return round((a/b-1)*100,2) if b else 'NA'
for (f,l,t,a),vals in groups.items():
    assert len(vals)==expected(l),(f,l,t,a,len(vals))
    d=dict((r,cols(c,p,x,m)) for c,p,x,m,r in vals)
    med=[int(median(v)) for v in zip(*d.values())]
    w.writerow([f,l,t,a,len(vals),*med])
    if a=='stock':continue
    ref='selected' if a=='selected-small' else 'stock'
    table={r:cols(c,p,x,m) for c,p,x,m,r in groups[f,l,t,ref]}
    pcts=[round(median((d[r][i]/table[r][i]-1)*100 for r in d),2) for i in (0,1,5,9)]
    out.writerow([f,l,t,a,ref,*pcts,med[4],int(median(row[4] for row in table.values()))])
