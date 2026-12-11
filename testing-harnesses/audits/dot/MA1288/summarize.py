import collections
import math
import re
import statistics
import sys

runs = {}
for line in open(sys.argv[1]):
    tokens = dict(re.findall(r'\b(\w+)=(-?\w[\w-]*)', line))
    if 'lane' not in tokens or 'pair' not in tokens:
        continue
    key = (tokens['lane'], int(tokens['pair']), int(tokens['mode']))
    row = runs.setdefault(key, {})
    if 'foreground' in line:
        for label in ('service', 'scheduled'):
            row[label] = [int(x) for x in re.search(label + r'_ns=\[([\d ]+)\]', line)[1].split()]
            assert len(row[label]) == 200
    else:
        row['elapsed'] = int(tokens['elapsed'])

def pct(values, fraction=0.95):
    return sorted(values)[math.ceil(fraction * len(values)) - 1]

lanes = collections.defaultdict(list)
for (lane, pair, mode), row in sorted(runs.items()):
    if 'elapsed' not in row or 'service' not in row:
        raise SystemExit(f'incomplete fixture {lane} {pair} {mode}')
    assert row['elapsed'] >= 50_000_000, ('fixed window not covered', lane, pair, mode)
    lanes[lane].append((pair, mode, row))

for lane, rows in sorted(lanes.items()):
    print(lane)
    results = {}
    for mode in (1, 2, 3):
        arms = [r for p, m, r in rows if m == mode]
        assert len(arms) == 6
        print(mode, 'offload_ms', round(statistics.median(r['elapsed'] for r in arms) / 1e6, 3))
        for metric in ('service', 'scheduled'):
            for label, window in (('fixed50', 50), ('fixed200', 200)):
                ps = [pct(r[metric][:window]) for r in arms]
                pools = [p for r in arms for p in r[metric][:window]]
                results[mode,metric,label] = ps
                print(metric, label, 'median_p95_us', round(statistics.median(ps) / 1e3, 2),
                      'pooled_p95_us', round(pct(pools) / 1e3, 2), 'worst_arm_p95_us', round(max(ps) / 1e3, 2))
    for metric in ('service', 'scheduled'):
        for label in ('fixed50', 'fixed200'):
            for m in (2, 3):
                print(metric, label, f'paired_p95_ratios_vs_late_mode{m}', [round(b/a, 3) for a, b in zip(results[1, metric, label], results[m, metric, label])])
