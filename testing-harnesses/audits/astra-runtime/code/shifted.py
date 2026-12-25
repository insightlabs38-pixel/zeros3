"""Read all records from paced and isolated shifted vet ranges.
Signed response payload only. CPU times still include the client and
any background work. No attempt to equate tiny requests with bulk."""
from pathlib import Path
from statistics import median
import sys
groups={}
def fields(s):
    return dict(x.split('=',1) for x in s.split() if '=' in x)
print('set label binary clients sideLong sideTiny runBop allocOp heapBop wallMS cpuSeconds throttledSeconds primaryMBs totalPayloadMBs p99MS')
for f in sys.argv[1:]:
    r=None
    for line in Path(f).read_text().splitlines():
        v=fields(line)
        if line.startswith('arm='):
            assert r is None
            r=v
            sides={}
            rows=[]
        if line.startswith('paced='):sides[v['paced']]=int(v['completed'])
        if line.startswith('periods='):th=int(v['throttledUS'])/1e6
        if line.startswith('case='):
            if v['case'].startswith('exe/4673/'):
                _,k,c,n=v['case'].split('/')
                n=int(n)
                a,b=sides.get('long-hist2',0),sides.get('tiny',0)
                payload=(n*int(k)+2033*a+4*b)*1024
                wall=float(v['wallMS'])
                label=r['arm']
                engine=dict(AD='AD',AX='AD',CN='CN',CX='CN')[label]
                rate=payload/(1000*wall)
                rows.append((r['set'],label,engine,c,a,b,v['packBop'] if r['NOTRACE']=='0' else '-',v['allocOp'],v['heapBop'],wall,round(float(v['cpuUSop'])*n/1e6,3),round(th,3),float(v['MBs']),round(rate,1),int(v['p99'])/1000))
            sides={}
        if line.strip()=='PASS':
            assert r and len(rows)==1
            print(*rows[0])
            groups.setdefault((r['set'],engine),[]).append(rows[0])
            r=None
    assert r is None
for k,v in groups.items():
    print(*k,'n',len(v),'median-primary',round(median(row[-3] for row in v),2),'median-all',round(median(row[-2] for row in v),2),'median-p99ms',round(median(row[-1] for row in v),2))
