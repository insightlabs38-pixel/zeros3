"""Native replicate control. Aggregate duplicates within each square row.
Deltas are additive. Keep all four rows. No hardware normalization."""
from pathlib import Path
from statistics import median
import sys
print("set spec arms metric medianDelta medianRatio lower deltas ratios")
for path in sys.argv[1:]:
    seq=[]
    shape=set()
    cases={}
    rows=[]
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==16 and lines[-1].startswith('probe=after')
    for line in lines:
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith("arm="):
            group=v['set']
            arm=v['arm']
            assert (group=="clean")==(v['NOTRACE']=="1")
            seq.append(arm)
        if line.startswith(("origin=","pack raw=")):shape.add(line)
        if line.startswith("probe=before"):before=float(v['cpuMS'])
        if line.startswith("cohort="):shared=int(v['logical'])
        if line.startswith("periods="):throttled=float(v['throttledUS'])
        if line.startswith("case="):
            n=int(v['case'].split('/')[-1])
            row={k:float(v[k]) for k in 'cpuUSop first95 p99 MBs packBop heapBop preads diskR'.split()}
            row.update(sharedMB=shared/n/1e6,throttledUS=throttled/n)
            cases.setdefault(v['case'],[]).append(row)
            rows.append(row)
        if line.startswith("guestCPUs="):steal=100*int(v['stealTicks'])/int(v['ticks'])
        if line.startswith("probe=after"):
            assert len(rows)==2
            for row in rows:row.update(stealPct=steal,probeMS=(before+float(v['cpuMS']))/2)
            rows.clear()
    assert len(seq)==16 and len(shape)==2 and len(cases)==2
    for j in range(4):assert set(seq[j::4])==set(('CF','A','ER','B'))
    for spec,entries in cases.items():
        assert len(entries)==16
        blocks=[dict(zip(seq[i:i+4],entries[i:i+4])) for i in range(0,16,4)]
        for t,c in [(('ER','B'),('CF','A')),(('A',),('CF',)),(('B',),('ER',))]:
            for k in entries[0]:
                def avg(row,labels):
                    return sum(row[x][k] for x in labels)/len(labels)
                values=[(avg(b,t),avg(b,c)) for b in blocks]
                delta=[x-y for x,y in values]
                ratio=[x/y for x,y in values if y]
                def show(vals):
                    return ','.join(f'{v:.4f}' for v in vals)
                print(group,spec,'+'.join(t)+'/'+'+'.join(c),k,round(median(delta),4),
                      round(median(ratio),4) if len(ratio)==4 else '-',sum(v<0 for v in delta),
                      show(delta),show(ratio) if len(ratio)==4 else '-')
