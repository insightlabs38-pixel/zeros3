"""summary.py out.jsonl: medians [min-max] over the rounds of holdout.sh."""
import json, sys, statistics as st, re
R = [json.loads(l) for l in open(sys.argv[1])]
g = {}
for r in R:
    g.setdefault((r['batch'], re.sub(r'-b\d+-r\d+$', '', r['label'])), []).append(r)
cols = [('settled MB', lambda r: r['alloc_settled']/1e6), ('journal MB settled', lambda r: r['parts_settled']['journal']/1e6),
        ('journal MB after online maintenance', lambda r: r['parts_online']['journal']/1e6), ('ingest written MB', lambda r: r['ingest_write_bytes']/1e6),
        ('ingest CPU s', lambda r: r['srv_ingest_cpu_ms']/1e3), ('maintenance CPU s', lambda r: r['srv_maint_cpu_ms']/1e3),
        ('settle s', lambda r: r['settle_wall_ms']/1e3), ('ack p50 ms', lambda r: r['ing_ack_p50_ms']), ('ack p99 ms', lambda r: r['ing_ack_p99_ms'])]
print('| records per append | arm | rounds | appends | ' + ' | '.join(c for c, _ in cols) + ' | exact, deep verify |')
print('|' + '---|' * (len(cols) + 5))
for (b, a), rs in sorted(g.items(), key=lambda x: (x[0][0], x[0][1] != 'pin', x[0][1])):
    v = []
    for _, f in cols:
        x = [f(r) for r in rs]
        v.append('%.3g [%.3g-%.3g]' % (st.median(x), min(x), max(x)))
    ok = all(r['rst_exact_streams'] == r['rst_streams'] and r['settled_verify_deep_rc'] == 0 and r['rg_range_bad'] == 0 and r['ing_failures'] == 0 for r in rs)
    print('| %d | %s | %d | %d | %s | %s |' % (b, a, len(rs), rs[0]['ing_acks'], ' | '.join(v), 'yes' if ok else 'NO'))
