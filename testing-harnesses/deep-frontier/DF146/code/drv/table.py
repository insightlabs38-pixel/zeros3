"""table.py JSONL: medians per batch size and arm as markdown; min..max where rounds differ matters (CPU, p50)."""
import json, statistics as st, sys
R = {}
for l in open(sys.argv[1]):
    d = json.loads(l); R.setdefault(d['batch'], {}).setdefault(d['name'], []).append(d)
def m(v, k, s=1): return st.median(x[k] for x in v) * s
for b in sorted(R, key=lambda b: b or 99):
    print('\n### %s records per batch\n\n| arm | n | acks | requests | p50 ms (range) | p99 ms | server CPU ms (range) | written MB | allocated MB | journal bytes/ack | again: replayed, p50 ms, bytes written |\n|---|---|---|---|---|---|---|---|---|---|---|' % (b or 'mixed'))
    for n, v in R[b].items():
        r = lambda k: '%.4g..%.4g' % (min(x[k] for x in v), max(x[k] for x in v))
        ag = ''
        if 'again_replayed' in v[0]:
            assert all(x['again_replayed'] == x['acks'] and x['verify_rc'] == 0 and x['again_exact'] > 0 for x in v)
            ag = '%d/%d, %.2f, %d' % (sum(x['again_replayed'] for x in v), sum(x['acks'] for x in v), m(v, 'again_p50_ms'), max(x['again_write_bytes'] for x in v))
        print('| %s | %d | %d | %d | %.3f (%s) | %.2f | %.0f (%s) | %.2f | %.2f | %.2f | %s |' % (n, len(v), m(v, 'acks'), m(v, 'requests'), m(v, 'p50_ms'), r('p50_ms'), m(v, 'p99_ms'),
            m(v, 'cpu_ms'), r('cpu_ms'), m(v, 'write_bytes', 1e-6), m(v, 'alloc', 1e-6), m(v, 'journal') / m(v, 'acks'), ag))
