import collections
import re
import statistics
import sys

rows = collections.defaultdict(list)
for path in sys.argv[1:]:
    for line in open(path):
        x = dict(re.findall(r'\b(\w+)=([\w-]+)', line))
        if 'versions' in x:
            rows[x['versions'], x['phase'], x['lane'], int(x['mode'])].append(x)
for k, v in rows.items():
    if k[-1]:
        continue
    cohort = k[:-1]
    arms = [rows[cohort + (mode,)] for mode in (0, 1, 2)]
    assert all(len(a) == 5 for a in arms)
    def med(a,field):
        return statistics.median(int(r[field]) for r in a) / 6
    print(*cohort, 'bytes', [round(med(a,'alloc'), 1) for a in arms],
          'median_us', [round(med(a,'wall') / 1000, 3) for a in arms])
