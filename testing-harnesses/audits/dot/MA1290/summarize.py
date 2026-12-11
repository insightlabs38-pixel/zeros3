import collections
import re
import statistics
import sys

runs = collections.defaultdict(dict)
for line in open(sys.argv[1]):
    d = dict(re.findall(r'\b(\w+)=(-?\w[\w-]*)', line))
    if 'elapsed' in d:
        runs[d['lane']].setdefault(int(d['mode']), {})[int(d['pair'])] = {k: int(v) for k, v in d.items() if k != 'lane'}

metrics = ('elapsed', 'prep', 'send', 'verify', 'publish')
for lane, modes in runs.items():
    print(lane)
    n = len(modes[0])
    assert n and modes[0].keys() == modes[1].keys()
    for mode, rows in sorted(modes.items()):
        print(mode, n, dict((k, round(statistics.median(r[k] for r in rows.values()) / 1e6, 3)) for k in metrics),
              'allocated', int(statistics.median(row['alloc'] for row in rows.values())))
    for i in modes[0]:
        a, b = modes[0][i], modes[1][i]
        assert all(a[k] == b[k] for k in ('source', 'reads', 'body', 'verified', 'puts', 'gets'))
    for key in ('elapsed', 'publish'):
        ratios = [round(modes[1][i][key] / modes[0][i][key], 3) for i in sorted(modes[0])]
        print(key, 'paired ratios', ratios, 'wins', sum(x < 1 for x in ratios), '/', n)
