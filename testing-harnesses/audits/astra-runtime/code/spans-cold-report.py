"""Per burst, after the first complete triplet. 'evict' is advisory.
diskR/W are Linux process counters. Compare the same burst immediately
afterwards. Linux may read ahead and host storage can still be cached.
Never infer a disk miss from the count or sizes of pack ReadAt calls.
p99 is the maximum of a tiny burst. Time is descriptive. Never drop
a comparison because the observed cold/warm separation was poor."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    rows=defaultdict(list)
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):group=v['diagnostic']
        if line.startswith('targets='):
            length=int(v['length'])
            assert length>0
            print(group,line)
        if line.startswith('turn='):r=v
        if line.startswith(('cohort=','work ','samples=','control=','periods=')):r.update(v)
        if line.startswith('guestCPUs='):print(group,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
        if not line.startswith('case='):continue
        spec=v['case']
        assert r['spec']==spec==r['cohort']==r['control']
        key,width,clients,n=spec.split('/')
        n=int(n)
        assert int(clients)==n
        r.update(v)
        mode=int(r['mode'])
        assert (group=='prefix')==(int(r['previewB'])>0)
        assert 0<=int(r['refused'])<=int(r['shares'])
        assert 0<=int(r['spans'])<=int(r['segmented'])<=round(n*float(r['preads']))
        if mode!=2:assert int(r['segmented'])==0
        if not mode or key=='bulk' or int(width):assert int(r['shares'])==0
        r['readMiB']=int(r['diskR'])/2**20
        r['packMiB']=int(r['packBop'])*n/2**20
        r['calls']=round(n*float(r['preads']))
        r['cpuMS']=float(r['cpuUSop'])*n/1000
        r['cores']=r['cpuMS']/float(r['wallMS'])
        r['expandedMiB']=int(r['expanded'])/2**20
        r['sharedMiB']=int(r['logical'])/2**20
        r['peakMiB']=int(r['highKiB'])/1024
        r['heldMiB']=int(r['heldMaxB'])/2**20
        rows[spec,r['burst']].append(r)
    fields='readMiB packMiB calls expandedMiB sharedMiB cpuMS wallMS first95 p99 peakMiB heldMiB'.split()
    extra='fgMax cores heapBop pipes excess shares refused spans segmented diskW throttledUS'.split()
    assert len(rows)==dict(native=6,held=2,prefix=4)[group]
    for (spec,phase),seq in rows.items():
        assert [int(r['turn']) for r in seq]==list(range(21))
        assert ''.join(r['mode'] for r in seq)=='012012120201210102021'
        print(group,spec,phase,'mode nonzeroDiskR',*fields,*extra)
        blocks=[{r['mode']:r for r in seq[i:i+3]} for i in range(3,21,3)]
        for mode in '012':
            print(group,spec,phase,mode,sum(b[mode]['readMiB']>0 for b in blocks),
                  *(round(median(float(b[mode][f]) for b in blocks),4) for f in fields+extra))
        for a,c in [('1','0'),('2','0'),('2','1')]:
            for f in fields:
                if not all(float(b[c][f]) for b in blocks):continue
                rr=[float(b[a][f])/float(b[c][f]) for b in blocks]
                print(group,spec,phase,a+'/'+c,f,round(median(rr),4),sum(x<1 for x in rr),*(round(x,4) for x in rr))
