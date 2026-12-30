"""Medians over all six orders after first triplet. The first burst
advises eviction of this fixture only, the second keeps that descriptor.
The explicit flag is acceptance of FADV_RANDOM during the pair, not
evidence a subsequent WILLNEED fetched any bytes. diskR/W are measured
guest process counters. A few clients cannot establish tail quantiles."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys

for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    groups=defaultdict(list)
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):group=v['diagnostic']
        if line.startswith('turn='):r=v
        if line.startswith(('explicit=','cohort=','control=','periods=','samples=')):r.update(v)
        if line.startswith('guestCPUs='):print(group,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
        if not line.startswith('case='):continue
        r.update(v)
        spec=v['case']
        assert spec==r['spec']==r['control']==r['cohort']
        key,width,clients,n=spec.split('/')
        n=int(n)
        assert int(clients)==n
        assert (group=='prefix')==(int(r['previewB'])>0)
        r['active']=int(r['explicit']=='true')
        if r['mode']!='2':assert not r['active']
        r['storage']=int(r['diskR'])/2**20
        r['pack']=int(r['packBop'])*n/2**20
        r['calls']=round(float(r['preads'])*n)
        r['cpuMS']=float(r['cpuUSop'])*n/1000
        r['cores']=r['cpuMS']/float(r['wallMS'])
        r['peakMiB']=int(r['highKiB'])/1024
        groups[spec,r['burst']].append(r)
    assert len(groups)==dict(native=6,held=4,prefix=4)[group]
    for (spec,phase),seq in groups.items():
        assert [int(r['turn']) for r in seq]==list(range(21))
        assert ''.join(r['mode'] for r in seq)=='012012120201210102021'
        blocks=[{r['mode']:r for r in seq[i:i+3]} for i in range(3,21,3)]
        fields='storage pack calls wallMS cpuMS first95 p99'.split()
        other='cores syscr fgMax peakMiB diskW throttledUS'.split()
        print(group,spec,phase,'arm active nonzero',*fields,*other)
        for k in '012':
            print(group,spec,phase,k,sum(b[k]['active'] for b in blocks),sum(b[k]['storage']>0 for b in blocks),
                  *(round(median(float(b[k][f]) for b in blocks),4) for f in fields+other))
        for a,c in [('2','0'),('2','1'),('1','0')]:
            for f in fields:
                if not all(float(b[c][f]) for b in blocks):continue
                ratios=[float(b[a][f])/float(b[c][f]) for b in blocks]
                print(group,spec,phase,a+'/'+c,f,round(median(ratios),4),sum(x<1 for x in ratios),*(round(x,4) for x in ratios))
