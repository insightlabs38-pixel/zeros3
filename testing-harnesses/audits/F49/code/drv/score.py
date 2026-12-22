"""F49 held-out scoring against FROZEN.md bars. Medians over rounds per (arm, spec, batch)."""
import json, sys, re, statistics as st, collections
rows = [json.loads(l) for l in open(sys.argv[1])]
g = collections.defaultdict(list)
for r in rows:
    m = re.match(r'h-(\w+)-(ho-\w+)-(\d+)-r(\d)', r['label'])
    g[(m[1], m[2], int(m[3]))].append(r)
def med(arm, spec, b, key, d=0):
    rs = g.get((arm, spec, b), [])
    v = [r.get(key, d) or 0 for r in rs]
    return st.median(v) if v else None
out = []
def line(s):
    out.append(s); print(s)
ok_all = True
def bar(name, val, limit, le=True):
    global ok_all
    good = val is not None and (val <= limit if le else val >= limit)
    ok_all &= good
    line('  %-58s %8s  bar %s %s  %s' % (name, ('%.3f' % val) if val is not None else 'n/a', '<=' if le else '>=', limit, 'PASS' if good else 'FAIL'))
    return good
for spec in ('ho-logs', 'ho-tele'):
    line('== ' + spec)
    for b, lim in ((1, 0.50), (16, 0.75)):
        a, o = med('append', spec, b, 'alloc_settled'), med('obj', spec, b, 'alloc_settled')
        bar('H1 settled append/obj batch %d' % b, a / o if a and o else None, lim)
    for b in (1, 16):
        a, o = med('append', spec, b, 'rst_restore_wall_ms'), med('obj', spec, b, 'rst_restore_wall_ms')
        bar('H2 restore wall append/obj batch %d' % b, a / o if a and o else None, 0.2)
        gets = [r['rst_gets'] for r in g[('append', spec, b)]]
        line('  H2 append restore GETs per round %s (segments)' % gets)
    for b in (1, 16):
        a, o = med('append', spec, b, 'srv_ingest_cpu_ms'), med('obj', spec, b, 'srv_ingest_cpu_ms')
        bar('H3 server CPU append/obj batch %d' % b, a / o if a and o else None, 1.35)
        a, o = med('append', spec, b, 'ing_ack_p99_ms'), med('obj', spec, b, 'ing_ack_p99_ms')
        bar('H3 ack p99 append/obj batch %d' % b, a / o if a and o else None, 1.5)
    for temp in ('cold', 'warm'):
        a, o = med('append', spec, 16, 'sel_%s_select_requests' % temp), med('obj', spec, 16, 'sel_%s_select_requests' % temp)
        bar('H5 %s selective requests append/obj' % temp, a / o if a and o else None, 0.05)
        ab, ob = med('append', spec, 16, 'sel_%s_select_bytes' % temp), med('obj', spec, 16, 'sel_%s_select_bytes' % temp)
        line('  H5 %s selective bytes append %s obj %s (must be equal)' % (temp, ab, ob))
        ok = ab == ob
        for q in ('time1pct', 'time10pct', 'series', 'series10pct'):
            a, o = med('append', spec, 16, 'sel_%s_q_%s_p95_ms' % (temp, q)), med('obj', spec, 16, 'sel_%s_q_%s_p95_ms' % (temp, q))
            if a is not None and o:
                bar('H5 %s %s p95 append/obj' % (temp, q), a / o, 0.2)
    a, p = med('obj', spec, 16, 'alloc_settled'), med('pinobj', spec, 16, 'alloc_settled')
    bar('A/A settled |cand/pin - 1| batch 16', abs(a / p - 1) if a and p else None, 0.02)
    a, p = med('obj', spec, 16, 'srv_ingest_cpu_ms'), med('pinobj', spec, 16, 'srv_ingest_cpu_ms')
    bar('A/A server CPU |cand/pin - 1| batch 16', abs(a / p - 1) if a and p else None, 0.15)
# H4 exactness
bad = [r['label'] for r in rows if r['rst_exact_streams'] != r['rst_streams'] or r.get('settled_verify_deep_rc', 1) != 0
       or r.get('rg_range_bad', 0) or r.get('sel_cold_select_bad', 0) or r.get('sel_warm_select_bad', 0) or r.get('ing_failures', 0)]
line('== H4 exactness: %d runs, %d with any inexact stream, failed deep verify, bad range/selective read or failed ack: %s' % (len(rows), len(bad), bad))
ok_all &= not bad
line('== table (medians): arm spec batch | settled MB | journal MB | ingest-time MB | online MB | srv CPU s | ack p50/p99 ms | restore ms | GETs')
for (arm, spec, b), rs in sorted(g.items(), key=lambda x: (x[0][1], x[0][2], x[0][0])):
    line('  %-8s %-8s %4d | %7.2f | %6.2f | %8.1f | %7.1f | %7.2f | %5.2f/%5.2f | %7.0f | %6d  (n=%d)' % (
        arm, spec, b, med(arm, spec, b, 'alloc_settled') / 1e6, st.median(r.get('parts_settled', {}).get('journal', 0) for r in rs) / 1e6,
        med(arm, spec, b, 'alloc_ingest') / 1e6, med(arm, spec, b, 'alloc_online') / 1e6, med(arm, spec, b, 'srv_ingest_cpu_ms') / 1e3,
        med(arm, spec, b, 'ing_ack_p50_ms'), med(arm, spec, b, 'ing_ack_p99_ms'), med(arm, spec, b, 'rst_restore_wall_ms'), med(arm, spec, b, 'rst_gets'), len(rs)))
line('ALL BARS PASS' if ok_all else 'SOME BARS FAIL (see above)')
if len(sys.argv) > 2:
    open(sys.argv[2], 'w').write('\n'.join(out) + '\n')
