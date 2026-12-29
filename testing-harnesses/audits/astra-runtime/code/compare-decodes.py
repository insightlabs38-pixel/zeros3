"""Reconcile exact decoder input and reused output from signed dispatch
controls before division or rounding. For early closes include discarded
work. An explicit range has chunk amplification, including edge records.
Controls have no compressed side body served by these pack readers."""
import sys
from collections import defaultdict
from pathlib import Path
from statistics import median
print('group case mode turnsWithSwitch medianRuns expandedB reusedB totalB packB CPUus activeCores stalledPeriods GCpauseUsPerTurn diskReadBPerTurn')
for path in sys.argv[1:]:
    groups=defaultdict(list)
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):name=v['diagnostic']
        if line.startswith('origin='):size=int(v['bytes'])
        if line.startswith('turn='):row=v.copy()
        if line.startswith(('work ','cohort=','control=','periods=','gcRuns=')):row.update(v)
        if not line.startswith('case='):continue
        spec=v['case']
        assert spec==row['spec']==row['cohort']==row['control']
        key,width,_,n=spec.split('/')
        n=int(n)
        preview=int(row['previewB'])
        total=int(row['expanded'])+int(row['logical'])
        if key=='bulk':assert total==0
        elif width=='0' and not preview:assert total==n*size
        else:assert total>=n*(int(width)*1024 or preview)
        row['total']=total
        row['cores']=n*float(v['cpuUSop'])/(1000*float(v['wallMS']))
        row['stalled']=int(row['throttled'])/max(1,int(row['periods']))
        row.update(v)
        groups[spec].append(row)
    for spec,rows in groups.items():
        assert len(rows)==21 and all(int(r['turn'])==i for i,r in enumerate(rows))
        if spec.split('/')[1]!='0' or int(rows[0]['previewB'])==0:
            assert len({r['total'] for r in rows})==1
        n=int(spec.split('/')[-1])
        for mode in '012':
            b=[r for r in rows[3:] if r['mode']==mode]
            assert len(b)==6
            def med(k):
                return median(float(r[k]) for r in b)
            print(name,spec,mode,sum(int(r['shares'])>0 for r in b),
                  *(round(med(k)/n,4) for k in ('shares','expanded','logical','total')),
                  *(round(med(k),4) for k in ('packBop','cpuUSop','cores','stalled','gcPauseUS','diskR')))
