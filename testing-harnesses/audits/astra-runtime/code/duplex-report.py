"""All process and signed PUT timings include the client. The high water
includes fixture setup. Timers overlap. A mixed reader loops for the
duration of the PUTs, so retain the different completed GET counts."""
from pathlib import Path
from statistics import median
import sys

for path in sys.argv[1:]:
    rows=[]
    current=None
    shape=set()
    for line in Path(path).read_text().splitlines():
        v=dict(p.split('=',1) for p in line.split() if '=' in p)
        if line.startswith('arm='):
            assert current is None
            current=v
            group=v['set']
            passed=False
        elif line.startswith('source='):shape.add(line)
        elif line.startswith('side='):current.update(sideN=v['n'],side95=v['p95'])
        elif line.startswith('upload='):current.update(v)
        elif line.startswith('handoff '):current.update(v)
        elif line=='PASS':passed=True
        elif line.startswith('probe=before'):current['before']=v['cpuMS']
        elif line.startswith('guestCPUs='):current['stealPct']=100*int(v['stealTicks'])/int(v['ticks'])
        elif line.startswith('probe=after'):
            assert passed and current['set']==group
            current['probeMS']=(float(current.pop('before'))+float(v['cpuMS']))/2
            n=int(current['upload'].split('/')[-1])
            assert (current['arm'] in 'TB')==(current['schedule']=='on')
            r={k:float(z) for k,z in current.items() if k not in ('arm','schedule','mode','upload','set')}
            if 'claims' in r:
                assert r['pipes']>0 and r['batches']>=r['claims'] and r['stolenB']<=r['inputB']
                if current['schedule']=='off':assert not r['claims'] and not r['stolenB']
                r['claimPct']=100*r['claims']/r['batches']
                r['takenPct']=100*r['stolenB']/r['inputB']
                r['pipedPct']=100*r['inputB']/(n*int(current['upload'].split('/')[0])*2**20)
                for k in list(r):
                    if k.endswith('NS'):r[k[:-2]+'USop']=r.pop(k)/n/1e3
            rows.append((current['arm'],r))
            current=None
    assert current is None and len(shape)==1
    order=''.join(x for x,_ in rows)
    assert order==('CTABTBCABATCACBT' if group=='single' else 'CTABBATC'),order
    blocks=[dict(rows[i:i+4]) for i in range(0,len(rows),4)]
    assert all(set(r)==set(rows[0][1]) for _,r in rows)
    print(group,'metric control trial ratio trialLower ratios AA BB')
    for k in rows[0][1]:
        def avg(b,s):
            return sum(b[c][k] for c in s)/len(s)
        def ratios(t,c):
            return [avg(b,t)/avg(b,c) for b in blocks if avg(b,c)]
        def show(t,c):
            seq=ratios(t,c)
            return ','.join(f'{v:.4f}' for v in seq) if len(seq)==len(blocks) else '-'
        q=ratios('TB','CA')
        print(group,k,*(round(median(avg(b,s) for b in blocks),3) for s in ['CA','TB']),
              round(median(q),4) if len(q)==len(blocks) else '-',sum(v<1 for v in q),show('TB','CA'),show('A','C'),show('B','T'))
