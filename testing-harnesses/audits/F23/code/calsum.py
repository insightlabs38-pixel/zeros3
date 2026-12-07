#!/usr/bin/env python3
"""calsum.py DIR: summarize calib.sh receipts (loadgen ops + proxy traces) as TSV."""
import json, os, sys, statistics as st
d = sys.argv[1]
def ops(p):
    try:
        return [json.loads(l) for l in open(os.path.join(d, p))]
    except FileNotFoundError:
        return []
def tr(p):
    try:
        return json.loads(open(os.path.join(d, p)).readline())
    except Exception:
        return {}
print('regime\tprobe\tops\texact_or_ok\tbytes\tspan_ms\tmbit_s\tp50_ms\tp99_ms\tproxy_requests\tproxy_conns\tproxy_max_inflight')
for r in ('unshaped', 'r20', 'r80', 'rj'):
    for k, f, tk in (('lat', 'lat', 'lat'), ('one', 'one', 'one'), ('four', 'four', 'four'), ('up', 'up', 'up'),
                     ('duplex-up', 'duplex-up', 'duplex'), ('duplex-down', 'duplex-down', 'duplex')):
        o = ops('%s-%s.jsonl' % (r, f))
        if not o:
            continue
        ok = sum(1 for x in o if x.get('exact') or (x.get('class') == 'put' and x.get('st') == 200))
        b = sum((x.get('len') if x.get('class') == 'put' else x.get('bytes')) or 0 for x in o)
        span = max(x['t0'] + x['ms'] for x in o) - min(x['t0'] for x in o)
        ms = sorted(x['ms'] for x in o)
        p99 = ms[min(len(ms) - 1, int(0.99 * len(ms)))]
        t = tr('%s-%s.trace' % (r, tk))
        print('%s\t%s\t%d\t%d\t%d\t%.1f\t%.1f\t%.1f\t%.1f\t%s\t%s\t%s' % (r, k, len(o), ok, b, span, b * 8 / 1e3 / span if span else 0,
              st.median(ms), p99, t.get('requests', ''), t.get('conns', ''), t.get('max_inflight', '')))
