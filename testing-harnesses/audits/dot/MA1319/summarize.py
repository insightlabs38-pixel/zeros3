import collections
import re
import statistics
import sys

rows = collections.defaultdict(list)
for path in sys.argv[1:]:
    for line in open(path):
        x = dict(re.findall(r'\b(\w+)=([\w-]+)', line))
        if 'dist' in x:
            rows[x['dist'], x['phase'], x['lane'], int(x['mode'])].append(x)
for k, a in rows.items():
    if k[-1]:
        continue
    cohort = k[:-1]
    arms = [rows[cohort + (mode,)] for mode in range(3)]
    assert all(len(v) == 5 for v in arms)
    def med(v,field):
        return statistics.median(int(x[field]) for x in v) / 3
    print(*cohort, 'keys', a[0]['keys'], 'examined', a[0]['examined'], 'selected', a[0]['selected'],
          'allocation', [int(med(v,'alloc')) for v in arms],
          'wall_ms', [round(med(v,'wall') / 1e6, 3) for v in arms])
