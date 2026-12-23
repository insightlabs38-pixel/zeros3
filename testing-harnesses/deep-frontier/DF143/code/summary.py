"""summary.py RUNS.jsonl: medians and ranges per arm and batch of the held-out runs."""
import json, statistics as st, sys
rows = {}
for l in open(sys.argv[1]):
    d = json.loads(l)
    name, b, r = d['label'].rsplit('-', 2)
    rows.setdefault((int(b[1:]), name), []).append(d)
cols = [('written MB', lambda d: d['ingest_write_bytes'] / 1e6), ('ingested MB', lambda d: d['alloc_ingest'] / 1e6),
        ('settled MB', lambda d: d['alloc_settled'] / 1e6), ('server CPU s', lambda d: d['srv_ingest_cpu_ms'] / 1e3),
        ('ack p50 ms', lambda d: d['ing_ack_p50_ms']), ('ack p99 ms', lambda d: d['ing_ack_p99_ms']),
        ('restore ms', lambda d: d['rst_restore_wall_ms']), ('GETs', lambda d: d['rst_gets']), ('range p50 ms', lambda d: d.get('rg_range_p50_ms', 0))]
print('| batch | arm | runs | ' + ' | '.join(c for c, _ in cols) + ' |\n|' + '---|' * (len(cols) + 3))
for (b, n), ds in sorted(rows.items(), key=lambda x: (x[0][0] or 1000, x[0][1])):
    out = []
    for _, f in cols:
        v = [f(d) for d in ds]
        m, lo, hi = st.median(v), min(v), max(v)
        out.append('%.4g' % m if hi - lo < 0.02 * max(m, 1e-9) else '%.4g (%.4g-%.4g)' % (m, lo, hi))
    print('| %s | %s | %d | %s |' % (b or 'mixed', n, len(ds), ' | '.join(out)))
bad = [d['label'] for ds in rows.values() for d in ds if d['rst_exact_streams'] != d['rst_streams'] or d['settled_verify_deep_rc'] or d['ing_failures'] or d.get('rg_range_bad', 0)]
print('\nruns with a failed request, an inexact stream or range, or a failed deep verification:', bad or 'none')
