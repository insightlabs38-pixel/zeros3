"""Read cache state at every cell boundary. No sum of counters across
caches except the two explicit charge totals. Process guest transfers
include concurrent work. A sampled peak is a separate observation."""
from pathlib import Path
from collections import Counter
import sys
print('set arm pass step case hits misses admits evictions clockB clockCap winHits winKept winB winCap totalB packBop diskR diskW')
for path in sys.argv[1:]:
    arm=cc=win=None
    count=Counter()
    shape={}
    for line in Path(path).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert arm is None
            arm=v['arm']
            group=v['set']
            trace=v['NOTRACE']=='0'
            count[arm]+=1
            step=0
            ok=False
        elif line.startswith('chunkHits='):
            assert cc is None
            cc=[int(v[k]) for k in ('chunkHits','misses','admits','evictions','keptB','budgetB')]
        elif line.startswith('cache={'):
            assert win is None
            w=dict(x.split(':',1) for x in line[7:-1].split())
            win=[int(w[k]) for k in ('SpanHits','SpanKept','Bytes','Budget')]
        elif line.startswith('case='):
            assert arm and cc and win and 0<=cc[-2]<=cc[-1] and 0<=win[-2]<=win[-1]
            step+=1
            conf=(v['case'],cc[-1],win[-1])
            assert shape.setdefault(step,conf)==conf
            print(group,arm,count[arm],step,v['case'],*cc,*win,cc[-2]+win[-2],v['packBop'] if trace else '-',v['diskR'],v['diskW'])
            cc=win=None
        elif line=='PASS':ok=True
        elif line.startswith('probe=after'):
            assert ok and step and len(shape)==step and arm and cc is win is None
            arm=None
    assert arm is None and count and set(count.values())=={4 if group=="revisit" else 2}
    if group=="revisit":assert set(count)=={"CF","A","EK","EA"} or set(count)=={"CF","A","ED","EA"}
