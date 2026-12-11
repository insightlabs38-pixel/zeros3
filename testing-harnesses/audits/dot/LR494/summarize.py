from collections import defaultdict
from statistics import median
import sys
groups=defaultdict(dict)
for line in open(sys.argv[1]):
    if ' LR494 mixed=' not in line: continue
    d=dict(x.split('=',1) for x in line.split(' LR494 ',1)[1].split())
    key=d['mixed'],d['procs'],d['arm'].rstrip('24')
    pair=int(d['pair'])
    assert pair not in groups[key]
    groups[key][pair]=d
metrics=('first_p99_us','first_service_p99_us','first_send_lag_p99_us',
         'burst_p99_us','all_service_p99_us','all_send_lag_p99_us','miss15ms','maint_us','yield_us')
assert len(groups)==16
for (shape,proc,arm),g in sorted(groups.items()):
    assert set(g)==set(range(4))
    assert len({tuple(t[k] for k in ('first_n','burst_n','quiet_n')) for t in g.values()})==1
    assert int(g[0]['first_n'])==168
    if arm=='baseline': assert all(int(t['packs_written'])==0 for t in g.values())  # no active pass
    else:
        ref=groups[shape,'2','unpaced']
        assert all(tuple(g[p][k] for k in ('packs_written','packs_retired','bytes_written','net_reclaimed'))==
                   tuple(ref[p][k] for k in ('packs_written','packs_retired','bytes_written','net_reclaimed'))
                   for p in g)
    print(shape,proc,arm,*(f'{m}={median(int(t[m]) for t in g.values())}' for m in metrics))
    n=sum(int(t['burst_n'])+int(t['quiet_n']) for t in g.values())
    print('  scheduled requests',n,'failed 15ms',sum(int(t['miss15ms']) for t in g.values()))
    if arm in ('serial','adaptive','fixed'):
        ref=groups[shape,proc,'unpaced']
        for m in metrics[:6]:
            print('  ',m,'wins',sum(int(g[p][m])<int(ref[p][m]) for p in g),'/ 4')
