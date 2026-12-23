"""Medians of holdout.jsonl per cell and arm, with (min-max) of the rounds. summary.py FILE > holdout.md"""
import json, statistics as st, sys
rows = [json.loads(l) for l in open(sys.argv[1])]
cells = list(dict.fromkeys(r['cell'] for r in rows)); arms = ['pin-a', 'pin-b', 'new']
def f(v): return '%.0f' % v if abs(v) >= 100 else '%.3g' % v
def c(rs, k):
    v = [r[k] for r in rs]; return '%s (%s-%s)' % (f(st.median(v)), f(min(v)), f(max(v)))
print('| cell | arm | acks/s | p50 ms | p95 ms | p99 ms | server CPU us/ack | written B/ack | allocated B/ack | peak RSS MB |\n|' + '---|' * 10)
for x in cells:
    for a in arms:
        rs = [r for r in rows if r['cell'] == x and r['arm'] == a]
        if rs: print('| %s | %s | %s |' % (x, a, ' | '.join(c(rs, k) for k in ('acks_s', 'p50', 'p95', 'p99', 'cpu_us_ack', 'wB_ack', 'alloc_ack', 'rss_mb'))))
if any('puts_s' in r for r in rows):
    print('\nLarge PUTs of the mix:\n\n| arm | PUT/s | p50 ms | p99 ms |\n|---|---|---|---|')
    for a in arms:
        rs = [r for r in rows if 'puts_s' in r and r['arm'] == a]
        print('| %s | %s |' % (a, ' | '.join(c(rs, k) for k in ('puts_s', 'put_p50', 'put_p99'))))
print('\n%d runs; failed requests %d, answers 503 %d, inexact objects %d of %d (%.0f MB read back)' % (len(rows), sum(r['fail'] for r in rows),
    sum(r['s503'] for r in rows), sum(r['inexact'] for r in rows), sum(r['objects'] for r in rows), sum(r['checked'] for r in rows) / 1e6))
