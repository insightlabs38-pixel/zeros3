"""Each block contains the three policies, one pair per policy.
Report same-descriptor evict minus repeat differences in natural units
before comparing policies. Show all six blocked contrasts and the range
of the overall median with each block omitted once. Repeat can itself
perform I/O or have different CPU and scheduling costs. No storage-only
latency, distributional tail or independence assumption."""
from collections import defaultdict
from pathlib import Path
from itertools import permutations
from statistics import median
import sys

def value(line):
    return dict(t.split('=',1) for t in line.split() if '=' in t)
def cells(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    key=value(lines[0])['diagnostic']
    data=defaultdict(dict)
    r=None
    for line in lines:
        if line.startswith('turn='):
            assert r is None
            r=value(line)
        if line.startswith(('cohort=','periods=','samples=','explicit=','case=')):
            r.update(value(line))
        if not line.startswith('case='):continue
        spec=r['case']
        assert spec==r['spec']
        t=int(r['turn'])
        n=int(spec.split('/')[-1])
        k=t,r['burst']
        assert k not in data[spec] and (r['mode']=='2' or r['explicit']=='false')
        data[spec][k]=dict(mode=r['mode'],io=int(r['diskR'])/2**20,pack=int(r['packBop'])*n/2**20,
                           wall=float(r['wallMS']),cpu=float(r['cpuUSop'])*n/1e3,
                           first=float(r['first95'])/1e3,throttled=int(r['throttledUS'])/1e3,
                           reuse=int(r['logical'])/2**20 if 'logical' in r else None)
        r=None
    assert r is None
    for spec,d in data.items():
        assert len(d)==42
        blocks=[]
        orders=set()
        for i in range(3,21,3):
            group={}
            for t in range(i,i+3):
                x,y=d[t,'evict'],d[t,'repeat']
                assert x['mode']==y['mode']
                group[x['mode']]=x,y
            orders.add(tuple(group))
            blocks.append(group)
        assert orders==set(permutations('012'))
        yield key,spec,blocks

print('set case arm metric median min_omit1 max_omit1 negative block1 block2 block3 block4 block5 block6')
def emit(key,case,arm,metric,seq):
    subs=[median(seq[:i]+seq[i+1:]) for i in range(6)]
    print(key,case,arm,metric,*(round(x,4) for x in [median(seq),min(subs),max(subs)]),
          sum(x<0 for x in seq),*(round(x,4) for x in seq))
for path in sys.argv[1:]:
    for key,case,blocks in cells(path):
        for m in '012':
            for f in ('io','wall','cpu','first','throttled'):
                emit(key,case,m,'evict-repeat-'+f,[b[m][0][f]-b[m][1][f] for b in blocks])
        for c in '01':
            for f in ('io','wall','cpu','first','throttled','pack','reuse'):
                x=[b['2'][0][f]-b[c][0][f] for b in blocks]
                y=[b['2'][1][f]-b[c][1][f] for b in blocks]
                emit(key,case,'2-'+c,'evict-'+f,x)
                emit(key,case,'2-'+c,'repeat-'+f,y)
                emit(key,case,'2-'+c,'difference-'+f,[a-b for a,b in zip(x,y)])
