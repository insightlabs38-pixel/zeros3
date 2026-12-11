from collections import defaultdict
from statistics import median
import sys

groups = defaultdict(dict)
for line in open(sys.argv[1]):
    if ' LR490 mixed=' not in line:
        continue
    fields = dict(x.split('=', 1) for x in line.split(' LR490 ', 1)[1].split())
    g = groups[fields['mixed'], fields['arm']]
    pair = int(fields.pop('pair'))
    assert pair not in g
    g[pair] = fields

metrics = ('first_p99_us','burst_p99_us','quiet_p99_us','overlap_n',
           'overlap_p99_us','miss15ms','maint_us','pace_us','packs_written',
           'packs_retired','bytes_written','net_reclaimed')
assert set(groups) == {(m,a) for m in ('true','false')
                       for a in ('baseline','unpaced','duty50','serial')}
for (shape,arm), trials in sorted(groups.items()):
    assert set(trials) == set(range(4))
    med = {name: median(int(t[name]) for t in trials.values()) for name in metrics}
    print(shape,arm,*(f'{k}={v}' for k,v in med.items()))
    if arm in ('duty50','serial'):
        other = groups[shape,'unpaced']
        comparable = sum(
            all(trials[p][name] == other[p][name] for name in
                ('packs_written','packs_retired','bytes_written','net_reclaimed'))
            for p in trials)
        print('  identical rewrite work:', comparable, '/ 4')
        for name in ('first_p99_us','burst_p99_us','quiet_p99_us','miss15ms','maint_us'):
            better = sum(int(trials[p][name]) < int(other[p][name]) for p in trials)
            ties = sum(trials[p][name] == other[p][name] for p in trials)
            print(f'  {name}: {better}/4 better; {ties} ties')
