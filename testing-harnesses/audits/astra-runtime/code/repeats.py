"""Repeat spread with two or more measurements per arm on the same cells.
Intervals span all pairings of observations (not confidence intervals).
Compare the range on unchanged executables with the mechanism counters.
A process CPU probe is descriptive, never a scaling or exclusion rule."""
import sys,statistics
from collections import defaultdict
from pathlib import Path
rows=defaultdict(lambda:defaultdict(list))
control=sys.argv[1]
for p in sys.argv[2:]:
    run=None
    for line in Path(p).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert run is None
            run=v
            completed=False
            cases=[]
            refs=[]
            steal=None
        elif line.startswith('probe='):
            refs.append(float(v['cpuMS']))
            if v['probe']=='after':
                assert completed and run and len(refs)==2 and steal is not None
                for obs in cases:
                    assert obs['MBs']>0 and obs['cpuUSop']>0
                    obs.update(steal=steal,zlib=statistics.mean(refs))
                    rows[run['set'],obs['case']][run['arm']].append(obs)
                run=None
        elif line.startswith('guestCPUs='):
            steal=100*int(v['stealTicks'])/int(v['ticks'])
        elif line.startswith('case='):
            cases.append({k:float(x) if k!='case' else x for k,x in v.items()})
        elif line=='PASS':
            assert cases
            completed=True
    assert run is None,p
print('set case trial controlN trialN controlRateSpread trialRateSpread allRateRatios allCPURatios allP99Ratios allFirst95Ratios controlStealPct trialStealPct controlZlibMS trialZlibMS')
def series(group,k):
    return [v[k] for v in group]
def spread(vals):
    return f'{min(vals):.3f}..{max(vals):.3f}'
for (tag,case),arms in sorted(rows.items()):
    ref=arms[control]
    assert len(ref)>1
    for arm,group in sorted(arms.items()):
        if arm==control:continue
        assert len(group)>1
        def ratios(k):
            return spread([b/a for a in series(ref,k) for b in series(group,k)])
        print(tag,case,arm,len(ref),len(group),
              *(spread(series(x,'MBs')) for x in (ref,group)),
              *(ratios(k) for k in ('MBs','cpuUSop','p99','first95')),
              *(spread(series(x,k)) for k in ('steal','zlib') for x in (ref,group)))
