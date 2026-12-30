"""Repeated controls A and B are identical native decoders. D is DV.
Skip only the first, fixed triplet. Workspace is reachable decoder
storage by capacity, excluding allocator rounding and retained pools."""
from pathlib import Path
from statistics import median
from itertools import permutations
import sys
lines=Path(sys.argv[1]).read_text().splitlines()
assert lines[-1]=='PASS'
print('file width comparisons tokens workspaceBase workspaceDV capacityRatio cpuBase cpuDV AAmin AAmedian AAmax ratiosToMean lower medianCPU medianWall')
n=0
for line in lines:
    v=dict(k.split('=',1) for k in line.split() if '=' in k)
    if 'source' in v:
        h=v
        rows=[]
    if 'arm' not in v:continue
    assert int(v['turn'])==len(rows)
    rows.append(v)
    if len(rows)<21:continue
    assert int(h['comparisons'])==int(h['blocks'])*30
    n+=1
    assert len(set(x['decoded'] for x in rows))==1
    base={x['workspace'] for x in rows if x['arm']!='D'}
    dv={x['workspace'] for x in rows if x['arm']=='D'}
    assert len(dv)==len(base)==1
    a,b=int(base.pop()),int(dv.pop())
    groups=[rows[i:i+3] for i in range(3,21,3)]
    assert set(tuple(s['arm'] for s in g) for g in groups)==set(permutations('ABD'))
    def cells(k):
        return [[float(x[k]) for x in sorted(g,key=lambda t:t['arm'])] for g in groups]
    cc=cells('cpuNSB')
    aa=[y/x for x,y,_ in cc]
    def calc(q):return [2*z/(x+y) for x,y,z in q]
    ratio=calc(cc)
    print(Path(h['source']).name,h['width'],h['comparisons'],h['tokens'],a,b,
          *(round(v,4) for v in [b/a,median((x+y)/2 for x,y,_ in cc),median(z for _,_,z in cc),
          min(aa),median(aa),max(aa),*ratio,sum(r<1 for r in ratio),median(ratio),median(calc(cells('wallNSB')))]))
assert n==12
