"""Capacity counts announced pages. Lifetime sums age at recycle, not
after pooling. The average normalizes by the complete signed turn,
including side drain. Early means before the last group member left."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
for path in sys.argv[1:]:
    groups=defaultdict(list)
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):name=v['diagnostic']
        if line.startswith('pageB='):page=int(v['pageB'])
        if line.startswith('origin='):size=int(v['bytes'])
        if line.startswith('turn='):row=v.copy()
        if line.startswith(('work ','periods=','cohort=','matched=')):row.update(v)
        if line.startswith('paced='):
            assert v['completed']==v['scheduled']==row['spec'].split('/')[-1]
            row['tiny99' if v['paced']=='tiny' else 'side99']=v['p99']
        if line.startswith('guestCPUs='):print(name,'stealPct',round(int(v['stealTicks'])*100/int(v['ticks']),2))
        if not line.startswith('case='):continue
        row.update(v)
        spec=v['case']
        assert spec==row['spec']==row['cohort'] and row['matched']=='burst'
        n=int(spec.split('/')[-1])
        assert int(row['charged'])==page*int(row['releases'])
        assert int(row['activePages'])==0 and int(row['earlyDrops'])<=int(row['releases'])
        if row['mode']=='0':assert int(row['earlyDrops'])==0
        if spec.split('/')[1]=='0':assert int(row['expanded'])+int(row['logical'])==size*n
        row['peakMiB']=page*int(row['peakPages'])/2**20
        row['avgMiB']=page*int(row['leaseUS'])/(float(row['wallMS'])*1000*2**20)
        row['earlyMiB']=page*int(row['earlyDrops'])/2**20
        for k in 'expanded logical charged refused'.split():row[k]=int(row[k])/n
        groups[spec].append(row)
    assert len(groups)==(2 if name=='held' else 1)
    for spec,rows in groups.items():
        assert [int(r['turn']) for r in rows]==list(range(14))
        assert ''.join(r['mode'] for r in rows)=='01011010010110'
        fields='avgMiB peakMiB expanded logical charged packBop heapBop cpuUSop MBs p99 side99 tiny99 fgFinish'.split()
        print(name,spec,'turn mode earlyMiB refused',*fields)
        for r in rows:print(*(round(float(r[k]),4) for k in ['turn','mode','earlyMiB','refused']+fields))
        for k in fields:
            rat=[]
            for i in range(2,14,2):
                a,b=sorted(rows[i:i+2],key=lambda r:r['mode'])
                if float(a[k])>0:rat.append(float(b[k])/float(a[k]))
            if len(rat)==6:print(name,spec,k,'median',round(median(rat),3),'all',*[round(x,3) for x in rat])
