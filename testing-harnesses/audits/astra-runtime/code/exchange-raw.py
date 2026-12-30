"""Bound activations of the additional 2 MiB input class on raw bulk.
The diagnostics count capacities, not Go allocator rounding. With no arena
requests, every checkout is from a fixed class. Every fresh capacity is a
subset of checkout capacities even when the same allocation is reused.
Enumerate all consistent inventories and report ambiguity explicitly."""
from pathlib import Path
import sys

# maxPackedChunkBytes + header, worker class, new compact input, input limit
sizes=(262144+44,1048576+262144,2097152,4194304)

def choices(cap,n,exact):
    for i in range(min(n,cap//sizes[0])+1):
        a=cap-i*sizes[0]
        for j in range(min(n-i,a//sizes[1])+1):
            b=a-j*sizes[1]
            if b%sizes[2]:continue
            for k in range(min(n-i-j,b//sizes[3])+1):
                h=b//sizes[2]-2*k
                if h>n-i-j-k or exact and i+j+h+k!=n:continue
                yield i,j,h,k

lines=Path(sys.argv[1]).read_text().splitlines()
assert lines[0]=='diagnostic=ordinary' and lines.count('PASS')==1
assert lines[-1].startswith('probe=after')
rows=[]
for line in lines:
    v=dict(t.split('=',1) for t in line.split() if '=' in t)
    if line.startswith('turn='):r=v
    if line.startswith(('periods=','bank ')):r.update(v)
    if not line.startswith('case=bulk/'):continue
    assert r['spec']==v['case']=='bulk/0/4/33' and r['step']=='0'
    assert not int(r['arena']) and not int(r['freshArena'])
    r.update(v)
    n=int(r['requests'])
    options=[]
    for x in choices(int(r['totalCap']),n,True):
        if r['mode']=='0' and x[2]:continue
        for y in choices(int(r['freshInput']),n,False):
            if sum(y)<int(r['small']) or any(a<b for a,b in zip(x,y)):continue
            options.append(y[2])
    assert options
    r['min'],r['max']=min(options),max(options)
    rows.append(r)
assert ''.join(r['mode'] for r in rows)=='012012120201210102021'
print('turn minNew maxNew cpuRatio readAtRatio requestRatio allocRatio throttleUS0 throttleUS1')
for j in range(3,21,3):
    x,y,_=sorted(rows[j:j+3],key=lambda r:r['mode'])
    print(y['turn'],y['min'],y['max'],*(round(float(y[k])/float(x[k]),3) for k in ('cpuUSop','packBop','requests','heapBop')),x['throttledUS'],y['throttledUS'])
