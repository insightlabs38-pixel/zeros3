import json,sys
"""per arm: totals, and the read block of every epoch that has one"""
arms={}
for f in sys.argv[1:]:
    for l in open(f):
        r=json.loads(l)
        if r.get('phase')=='verify-deep': assert r['ok'],r
        if 'epoch' in r: arms.setdefault(r['arm'],{})[r['epoch']]=r
al=lambda x:(x['total']-x.get('plan-cache',0))/1e6
for a,run in arms.items():
    rs=[run[k] for k in sorted(run)]
    print('%-8s maint CPU %.1f  s %.1f  writes %.0f MB  mean auth %.1f  hwm %.0f MB'%(a,sum(r['maint_cpu'] for r in rs),sum(r['maint_s'] for r in rs),sum(r['maint_wr'] for r in rs)/1e6,sum(al(r['alloc']) for r in rs)/len(rs),max(r['hwm'] for r in rs)/1e6))
    for r in rs:
        if 'cold_read_s' in r:
            q=r.get('quiet',{}).get('alloc')
            print('   e%-2d auth %.1f%s live %.0f | cold s %.2f cpu %.1f p50 %.1f p99 %.0f | warm s %.2f cpu %.1f p50 %.1f p99 %.0f | 4k cold %.2f/%.1f warm %.2f/%.1f'%(r['epoch'],al(r['alloc']),' quiet %.1f'%al(q) if q else '',r['logical']/1e6,r['cold_read_s'],r['cold_read_cpu'],r['cold_rel_p50'],r['cold_rel_p99'],r['warm_read_s'],r['warm_read_cpu'],r['warm_rel_p50'],r['warm_rel_p99'],r['cold_r4k_p50'],r['cold_r4k_p99'],r['warm_r4k_p50'],r['warm_r4k_p99']))
