"""Pair the literal work and side completions in CSI. Totals include
warmups only in the first line per spec. No guest-time corrections."""
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys

def report(p):
    groups=defaultdict(list)
    lines=Path(p).read_text().splitlines()
    assert lines.count('PASS')==1 and sum(l.startswith('probe=after') for l in lines)==1
    for l in lines:
        v=dict(t.split('=',1) for t in l.split() if '=' in t)
        if l.startswith('diagnostic='):
            name=v['diagnostic']
        if l.startswith('turn='):
            r={'mode':int(v['mode']),'turn':int(v['turn']),'side':0}
        if l.startswith(('work ','periods=')):
            r.update({k:int(x) for k,x in v.items()})
        if l.startswith('paced='):
            r['side']+=int(v['completed'])
        if l.startswith('case='):
            assert r['failed']==0 and r['carried']<=r['passed']
            for k in ('cpuUSop','p99','wallMS','heapBop','diskR','diskW','packBop'):
                r[k]=float(v[k])
            r['wire']=r['fullWire']+r['seekWire']
            r['expandedB']=r['expanded']+r['fullDecoded']
            r['active']=int(r['carried']!=0)
            groups[v['case']].append(r)
    for spec,g in groups.items():
        assert [r['turn'] for r in g]==list(range(14))
        assert ''.join(str(r['mode']) for r in g)=='01011010010110'
        n=int(spec.split('/')[-1])
        totals='sought failed carried fullBusy'.split()
        print(name,spec,'all',*[f'{k}={sum(r[k] for r in g)}' for k in totals])
        fields='lowered sought fullBusy wire expandedB returned carried side throttledUS cpuUSop p99 heapBop diskR diskW packBop'.split()
        print(name,spec,'mode','activeTurns',*fields)
        for mode in (0,1):
            rows=[r for r in g[2:] if r['mode']==mode]
            vals=[]
            for k in fields:
                den=n if k in fields[:7] else 1
                vals.append(round(median(r[k]/den for r in rows),3))
            print(name,spec,mode,sum(r['active'] for r in rows),*vals)
        for a,b in zip(g[2::2],g[3::2]):
            if a['mode']:a,b=b,a
            if not a['expandedB'] and not b['expandedB']:
                print(name,spec,'no-large-literal',a['turn'],b['turn'],
                      'p99Ratio',round(b['p99']/a['p99'],3),'side',a['side'],b['side'],
                      'throttledUS',a['throttledUS'],b['throttledUS'])
for f in sys.argv[1:]:
    report(f)
