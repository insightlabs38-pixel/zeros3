"""Check opportunity via independently verified requests and traced pack
read volume, in both orders. No significance assumption or extrapolation
to storage device traffic. Never subtract launch counts from record counts."""
from collections import defaultdict
import sys
cells=defaultdict(lambda:defaultdict(list))
for path in sys.argv[1:]:
    arm=None
    for line in open(path):
        d=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert arm is None
            arm=d
            batch=[]
        if line.startswith('case='):
            assert arm is not None
            batch.append(d)
        if line.strip()=='PASS':
            assert arm and batch
            if arm['NOTRACE']=='0':
                for row in batch:cells[arm['set'],row['case']][arm['arm']].append(row)
            arm=None
    assert arm is None
print('set case pair refMB trialMB readsRatio cpuRatio throughputRatio allocRatio rssHwmRatio p99Ratio')
for key,c in sorted(cells.items()):
    assert set(c)=={'XP','AE'} and len(c['XP'])==len(c['AE'])==2
    for j,(x,y) in enumerate(zip(c['XP'],c['AE'])):
        assert x['case']==y['case']
        a,b=(int(p['packBop']) for p in (x,y))
        if key[0] in ('apart','hold-apart'):assert a==b, (key,a,b)
        print(*key,j+1,f'{a/1e6:.4f}',f'{b/1e6:.4f}',
              *(f"{float(y[k])/float(x[k]):.3f}" if float(x[k]) else '-' for k in ('preads','cpuUSop','MBs','heapBop','rssKiB','p99')))
