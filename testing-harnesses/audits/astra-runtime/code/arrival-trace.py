"""Pair trace on and off by binary, workload and position. Odd positions
trace first. The four blocks are the units for leave-one-out sensitivity.
No normalization or removal of observations. The two cells inside a
process are repeated measures. Capacity is cumulative, not a peak."""
import sys
from statistics import median
from pathlib import Path

def read(path,trace):
    shape=set()
    rows=[]
    for line in Path(path).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert int(v['NOTRACE'])==1-trace
            arm=v['arm']
            status=False
            cells={}
        elif line.startswith(('origin=','pack raw=')):shape.add(line)
        elif line.startswith('probe=before'):before=float(v['cpuMS'])
        elif line.startswith('cohort='):share=v
        elif line.startswith('periods='):sched=v
        elif line.startswith('case='):
            spec=v['case']
            assert spec==share['cohort'] and spec not in cells
            n=int(spec.split('/')[-1])
            assert trace==int(float(v['packBop'])>0)
            cells[spec]=dict(cpu=float(v['cpuUSop'])/1000,wall=float(v['wallMS']),p99=float(v['p99']),
                             shared=int(share['logical'])/n/1e6,pages=int(share['charged'])/n/1e6,
                             refused=int(share['refused']),pack=float(v['packBop'])/1e6,
                             throttle=int(sched['throttledUS'])/n/1000)
        elif line=='PASS':status=True
        elif line.startswith('guestCPUs='):steal=int(v['stealTicks'])/int(v['ticks'])*100
        elif line.startswith('probe=after'):
            assert status and len(cells)==2
            for x in cells.values():
                x.update(steal=steal,probe=(before+float(v['cpuMS']))/2)
            rows.append((arm,cells))
    assert len(rows)==16 and len(shape)==2
    return rows,shape

(a,x),(b,y)=read(sys.argv[1],1),read(sys.argv[2],0)
assert x==y
arms=[s for s,_ in a]
assert arms==[s for s,_ in b]=='CF ER A B ER B CF A B A ER CF A CF B ER'.split()
def show(xs):
    return ','.join(f'{x:.3f}' for x in xs)
print('spec metric tracedDelta cleanDelta interaction traceRows cleanRows diffRows omitOneInteraction')
for case in a[0][1]:
    for key in ['cpu','wall','p99','probe','steal','throttle','shared','pages','refused','pack']:
        def blocks(rows):
            return [sum((1 if name in ('ER','B') else -1)*z[case][key] for name,z in rows[i:i+4])/2 for i in range(0,16,4)]
        tr,cl=blocks(a),blocks(b)
        both=key not in ('shared','pages','refused','pack')
        delta=[l-r for l,r in zip(tr,cl)]
        omit=[median(delta[:i]+delta[i+1:]) for i in range(4)]
        print(case,key,round(median(tr),3),round(median(cl),3) if both else '-',
              round(median(delta),3) if both else '-',show(tr),show(cl) if both else '-',
              show(delta) if both else '-',show(omit) if both else '-')
    for trial in [False,True]:
        for first in [True,False]:
            q=[z[case]['cpu']/w[case]['cpu'] for i,((name,z),(_,w)) in enumerate(zip(a,b))
               if (name in ('ER','B'))==trial and (i%2==0)==first]
            assert len(q)==4
            print(case,'traced/clean CPU','ER' if trial else 'CF','first' if first else 'second',round(median(q),3),show(q))
