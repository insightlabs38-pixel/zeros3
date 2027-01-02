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
    geometry={}
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==16 and lines[-1].startswith('probe=after')
    for line in lines:
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith("arm="):
            group=v['set']
            arm=v['arm']
            assert v["NOTRACE"]=="0"
            seq.append(arm)
        if line.startswith(("origin=","pack raw=")):shape.add(line)
        if line.startswith("probe=before"):before=float(v['cpuMS'])
        if line.startswith("cohort="):
            shared=int(v['logical'])
            assert shared==int(v['groups'])==int(v['charged'])==0
        if line.startswith("decode="):records=int(v['records'])
        if line.startswith("chunkHits="):assert int(v['chunkHits'])==int(v['admits'])==0
        if line.startswith("periods="):throttled=float(v['throttledUS'])
        if line.startswith("case="):
            n=int(v['case'].split('/')[-1])
            row={k:float(v[k]) for k in 'cpuUSop first95 p99 MBs packBop heapBop preads diskR'.split()}
            key=(records,row['packBop'],row['preads'])
            assert all(val>0 for val in key) and geometry.setdefault(v['case'],key)==key,(key,geometry)
            row.update(throttledUS=throttled/n)
            cases.setdefault(v['case'],[]).append(row)
            rows.append(row)
        if line.startswith("guestCPUs="):steal=100*int(v['stealTicks'])/int(v['ticks'])
        if line.startswith("probe=after"):
            assert len(rows)==3
            for row in rows:row.update(stealPct=steal,probeMS=(before+float(v['cpuMS']))/2)
            rows.clear()
    assert len(seq)==16 and len(shape)==2 and len(cases)==3
    for j in range(4):assert set(seq[j::4])==set(('CF','A','EI','B'))
    print('geometry',group,geometry)
    for spec,entries in cases.items():
        assert len(entries)==16
        blocks=[dict(zip(seq[i:i+4],entries[i:i+4])) for i in range(0,16,4)]
        for t,c in [(('EI','B'),('CF','A')),(('A',),('CF',)),(('B',),('EI',))]:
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
