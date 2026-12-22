"""Summarize driver jsonl: medians over repeats per label stem (label minus -rN)."""
import json, sys, re, statistics as st, collections
rows = [json.loads(l) for f in sys.argv[1:] for l in open(f)]
g = collections.defaultdict(list)
for r in rows:
    g[re.sub(r'-r\d+$', '', r['label'])].append(r)
cols = [('n', None), ('req', 'ing_requests'), ('ack50', 'ing_ack_p50_ms'), ('ack99', 'ing_ack_p99_ms'), ('srvCPUms', 'srv_ingest_cpu_ms'),
        ('allocIng', 'alloc_ingest'), ('allocOnl', 'alloc_online'), ('allocSet', 'alloc_settled'), ('jrnSet', None), ('rstMs', 'rst_restore_wall_ms'),
        ('gets', 'rst_gets'), ('exact', None), ('vd', 'settled_verify_deep_rc')]
print(' '.join('%-36s' % 'label' if i == 0 else '%9s' % c for i, (c, _) in enumerate([('label', None)] + cols)))
for k, rs in g.items():
    out = ['%-36s' % k]
    for c, f in cols:
        if c == 'n':
            v = len(rs)
        elif c == 'jrnSet':
            v = st.median(r.get('parts_settled', {}).get('journal', 0) for r in rs)
        elif c == 'exact':
            v = '%d/%d' % (min(r['rst_exact_streams'] for r in rs), rs[0]['rst_streams'])
        else:
            v = st.median(r.get(f, 0) or 0 for r in rs)
        out.append('%9s' % (('%.2f' % v) if isinstance(v, float) and v < 100 else (int(v) if isinstance(v, float) else v)))
    print(' '.join(out))
