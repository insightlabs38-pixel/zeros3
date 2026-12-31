"""Break out work per GET and throttling by period count.
The last column is frequency, never percentage of CPU time lost. The
work counters include all clients. No pooling across signed processes."""
from collections import defaultdict
from statistics import median
from pathlib import Path
import sys
groups=defaultdict(dict)
for f in sys.argv[1:]:
    for line in Path(f).read_text().splitlines():
        v=line.split()
        if v[0]=='set':h=v
        elif v[1].isdigit() and v[2]!='0':
            row=dict(zip(h,v,strict=True))
            j=int(row['block'])
            group=groups[row['set']].setdefault(j,{})
            assert row['mode'] not in group
            group[row['mode']]={k:float(row[k]) for k in h[5:]}
print('set mode medians MBdecoded MBprefix MBdisplaced MBresumed MBdigest MBpack savedB opUS fgUS hist99 tiny99 throttledPeriodFraction')
metrics='decoded prefix displaced resumed hash packBop saved cpuUSop fgFinish long-hist4_p99 tiny_p99 fraction'.split()
for g,blocks in groups.items():
    assert len(blocks)==6 and all(len(b)==3 for b in blocks.values())
    for arm in '012':
        print(g,arm,'medians',*(round(median(b[arm][k] for b in blocks.values())/(1e6 if i<6 else 1),4) for i,k in enumerate(metrics)))
    for ctl in '01':
        for k in ['cpuUSop','fgFinish','p99','long-hist4_p99','tiny_p99','decoded','packBop','fraction']:
            delta=[b['2'][k]-b[ctl][k] for b in blocks.values()]
            omit=[median(delta[:i]+delta[i+1:]) for i in range(6)]
            print(g,'2-'+ctl,k,'lower',sum(d<0 for d in delta),'median',round(median(delta),4),'omit1',round(min(omit),4),round(max(omit),4))
