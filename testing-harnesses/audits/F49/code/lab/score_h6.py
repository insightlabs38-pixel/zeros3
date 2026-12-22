"""F49 H6 (frozen) on the held-out layout lab, plus the typed-Parquet comparator."""
import json, sys, collections
rows = [json.loads(l) for f in sys.argv[1:-1] for l in open(f)]
by = collections.defaultdict(dict)
for r in rows:
    by[r['stream']][r['kind']] = r
out = []
def p(s):
    out.append(s); print(s)
ok = True
p('H6a ho-tele: hybrid single-series fetched <= 0.33x ordered and stored <= 1.10x ordered')
for s in ('nab-realTraffic', 'nab-realTweets', 'nab-realAdExchange'):
    o, h = by[s]['ordered'], by[s]['hybrid']
    f = h['q_series_fetched_med'] / o['q_series_fetched_med']; st = h['stored'] / o['stored']
    good = f <= 0.33 and st <= 1.10; ok &= good
    p('  %-20s series fetched %.3f  stored %.3f  %s' % (s, f, st, 'PASS' if good else 'FAIL'))
o, se = by['acc-nginx_logs']['ordered'], by['acc-nginx_logs']['series']
good = se['stored'] / o['stored'] >= 1.5; ok &= good
p('H6b nginx (%d series): series stored / ordered = %.3f (bar >= 1.5) %s' % (o['series'], se['stored'] / o['stored'], 'PASS' if good else 'FAIL'))
p('H6c time1pct fetched: ordered <= hybrid on every held-out stream with more than one series')
for s, d in by.items():
    if d['ordered']['series'] <= 1:
        continue
    a, b = d['ordered']['q_time1pct_fetched_med'], d['hybrid']['q_time1pct_fetched_med']
    good = a <= b; ok &= good
    p('  %-20s ordered %7d hybrid %7d  %s' % (s, a, b, 'PASS' if good else 'FAIL (%.3f)' % (a / b)))
p('Typed Parquet (declared schema: time, series id, exact value text; zstd) vs ordered DEFLATE frames, telemetry:')
for s in ('nab-realTraffic', 'nab-realTweets', 'nab-realAdExchange'):
    d = by[s]
    for k in ('parquet-typed', 'parquet-typed-series'):
        if k in d:
            p('  %-20s %-21s stored %.3f of ordered; series fetched %.3f; time1pct fetched %.3f; exact %s' % (
                s, k, d[k]['stored'] / d['ordered']['stored'], d[k]['q_series_fetched_med'] / d['ordered']['q_series_fetched_med'],
                d[k]['q_time1pct_fetched_med'] / d['ordered']['q_time1pct_fetched_med'], d[k]['restore_exact']))
p('H6 overall: ' + ('PASS' if ok else 'FAIL (as frozen; see lines above)'))
open(sys.argv[-1], 'w').write('\n'.join(out) + '\n')
