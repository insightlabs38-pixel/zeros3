"""Report acquired capacities and bytes per GET, peak concurrent capacity
per case. Peaks include stored wire, mutable decode arenas and serial pages.
They exclude idle pools, metadata and client heap. No RSS inference."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
keys='pipeline jobs workerB inlineB switched serialB align suffixB reusedB allShared inflated pageB wireB arenaB'.split()
peak='high highPage highWire highArena'.split()
native='cpuUSop MBs p99 first95 heapBop packBop preads diskR'.split()
fields=native+keys+peak
order='0132 1203 2310 3021 2310 3021 0132 1203'.split()
for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    data=defaultdict(list)
    for line in lines:
        v=dict(w.split('=',1) for w in line.split() if '=' in w)
        if line.startswith('diagnostic='):group=v['diagnostic']
        if line.startswith('block='):
            spec=v['spec']
            j,t=divmod(len(data[spec]),4)
            assert (int(v['block']),int(v['turn']),v['mode'])==(j,t,order[j][t])
            m=v['mode']
            n=int(spec.split('/')[-1])
        if line.startswith('cursor '):
            r={k:int(v[k]) for k in keys+peak}
            assert r['pipeline']>=r['switched']>=r['align']
            assert r['serialB']>=r['suffixB']>=r['reusedB']
            assert r['allShared']>=r['reusedB']
            if m!='2':assert r['switched']==0
            if m=='1':assert all(r[k]==0 for k in 'pipeline jobs workerB inlineB serialB'.split())
            assert all(int(v[k])==0 for k in 'active livePage liveWire liveArena'.split())
        if line.startswith('cohort='):
            assert spec==v['cohort'] and int(v['charged'])==r['pageB'] and int(v['logical'])==r['allShared']
        if line.startswith('case='):
            assert v['case']==spec
            data[spec].append({**{k:r[k]/n for k in keys},**{k:r[k] for k in peak},**{k:float(v[k]) for k in native}})
    assert len(data)==(1 if group=='wide' else 2)
    for spec,rows in data.items():
        assert len(rows)==32
        blocks=[dict(zip(o,rows[4*j:4*j+4])) for j,o in enumerate(order)]
        print(group,spec)
        print('mode',*fields)
        for m in '0123':
            print(m,*(round(median(b[m][k] for b in blocks),3) for k in fields))
        print('pair metric median lower blocks')
        for a,c in [('3','0'),('1','03'),('2','03'),('2','1')]:
            for k in native+['workerB','serialB','allShared','inflated','pageB','wireB','arenaB']+peak:
                ratio=k in native and k!='diskR'
                pairs=[(b[a][k],sum(b[t][k] for t in c)/len(c)) for b in blocks]
                x=[v/u if ratio else v-u for v,u in pairs]
                print(a+'/'+c,k if ratio else k+'Delta',round(median(x),3),sum(v<ratio for v in x),
                      ','.join(f'{v:.3f}' for v in x))
