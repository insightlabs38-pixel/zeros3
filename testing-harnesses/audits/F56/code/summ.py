#!/usr/bin/env python3
"""summ.py FILE...: one line per row of f56panel output."""
import json, sys
for fn in sys.argv[1:]:
    for l in open(fn):
        r = json.loads(l); a = r.get('alloc', {})
        if r['phase'] == 'push':
            print("%-10s %-5s e%d %-36s sent=%6.1fMB alloc=%7.2fMB bodies=%s maint=%.1fs cpu=%.1fs passes=%s" % (r['arm'], r['keys'], r['epoch'], r['image'][-34:], r['sent']/1e6, a['total']/1e6, a.get('bodies'), r.get('maint_s', 0), r.get('maint_cpu', 0), r.get('passes')))
        elif r['phase'] == 'end':
            q = r.get('quiet', {})
            print("%-10s %-5s END logical=%.1fMB alloc=%.2fMB quiet_alloc=%.2fMB quiet_s=%.1f quiet_cpu=%.1f hwm=%.0fMB" % (r['arm'], r['keys'], r['logical']/1e6, a['total']/1e6, q.get('alloc', {}).get('total', 0)/1e6, q.get('s', 0), q.get('cpu', 0), r['hwm']/1e6))
        elif r['phase'] == 'reads':
            print("%-10s %-5s READS first=%.2fs cpu=%.2f p95=%.0fms warm=%.2fs 4k p50/p95/p99=%.2f/%.2f/%.2f 1m p50/p95=%.1f/%.1f hwm=%.0fMB" % (r['arm'], r['keys'], r['first_whole_s'], r['first_whole_cpu'], r['first_p95_ms'], r['warm_whole_s'], r['r4k_p50_ms'], r['r4k_p95_ms'], r['r4k_p99_ms'], r['r1m_p50_ms'], r['r1m_p95_ms'], r['hwm']/1e6))
        else:
            print("%-10s %-5s %s ok=%s %.1fs" % (r['arm'], r['keys'], r['phase'], r.get('ok'), r.get('wall_s', 0)))
