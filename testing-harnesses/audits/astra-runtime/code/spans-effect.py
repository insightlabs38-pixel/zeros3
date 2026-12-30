"""DO and DL vs both contemporaneous CF executions in each half.
A matches CF exactly. DOlower and DOhigher count halves outside both controls,
not significance. Ratios against the geometric midpoint for context
only. Retain control disagreement, all directions and every pair."""
from collections import defaultdict
from math import sqrt
from pathlib import Path
import sys

def summary(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==8 and lines[-1].startswith('probe=after')
    data=defaultdict(lambda: defaultdict(list))
    shape=set()
    layout=[]
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            arm,group=v['arm'],v['set']
            layout.append(arm)
        if line.startswith('origin='):origin=line
        if line.startswith('pack raw='):shape.add((origin,line))
        if line.startswith('cohort='):cohort=v
        if line.startswith('samples='):sample=v
        if line.startswith('case='):
            assert v['case']==cohort['cohort']
            n=int(v['case'].split('/')[-1])
            if group=='sampled':v.update(sample)
            v['sharedMB']=int(cohort['logical'])/n/1e6
            v['cores']=float(v['cpuUSop'])*n/1000/float(v['wallMS'])
            data[v['case']][arm].append(v)
    assert layout[:4]==layout[4:][::-1] and set(layout)==set(('CF','A','DL','DO')) and len(shape)==1
    for spec,cells in data.items():
        print(group,spec,'metric A/CF-1 A/CF-2 DL/mid-1 DL/mid-2 DO/mid-1 DO/mid-2 DO/DL-1 DO/DL-2 DOlower DOhigher')
        assert all(len(seq)==2 for seq in cells.values())
        fields='MBs cpuUSop first95 p99 heapBop packBop preads sharedMB cores'.split()
        if group=='sampled':fields+=['highKiB','heldMaxB']
        for k in fields:
            cf,a,dl,do=[[float(r[k]) for r in cells[label]] for label in ('CF','A','DL','DO')]
            mid=[sqrt(x*y) for x,y in zip(cf,a)]
            if not all(mid) or not all(dl):continue
            ratios=[round(t/c,4) for targets,controls in [(a,cf),(dl,mid),(do,mid),(do,dl)] for t,c in zip(targets,controls)]
            print(group,spec,k,*ratios,sum(x<min(y,z) for x,y,z in zip(do,cf,a)),sum(x>max(y,z) for x,y,z in zip(do,cf,a)))
for path in sys.argv[1:]:summary(path)
