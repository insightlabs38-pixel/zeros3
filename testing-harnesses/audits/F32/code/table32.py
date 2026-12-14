#!/usr/bin/env python3
"""table32.py RUNFILE...: one TSV row per lab run (measured values parsed from the run's F32 lines)."""
import sys, re, json, os
cols=['fam','pol','tag','s1','s2','plan','forms','opt_cpu','opt_wall','rss_mb','r4k_first_p50','r4k_warm_p50','r4k_warm_p99','r4k_cpu_us','whole_p50_ms','whole_MBps','units_per_read','plain_per_read','canon_streams','canon_mat','plan_bytes','cdconly_bytes','plan_cold4k_us','plan_decoded4k','check']
print('\t'.join(cols))
for fn in sys.argv[1:]:
    b=os.path.basename(fn)[:-4].split('.')
    r={'fam':b[0],'pol':b[1],'tag':b[2]}
    for l in open(fn,errors='replace'):
        f=l.rstrip('\n').split('\t')
        kv=lambda: dict(x.split('=',1) for x in f if '=' in x)
        if f[0]=='F32SNAP':
            d=kv(); r[f[1]]=d['phys_noplan']; r['plan']=d['plan_alloc']; r['forms']=d.get('forms','').replace(' ',',')
        elif f[0]=='F32STAGE' and f[1]=='optimize':
            d=kv(); r['opt_cpu']=d['cpu']; r['opt_wall']=d['wall']
        elif l.startswith('F32TIME'):
            m=re.search(r'maxrss_kb=(\d+)',l); r['rss_mb']=str(int(m.group(1))//1024)
        elif f[0]=='F32READ':
            d=kv()
            if f[1]=='range4k_first': r['r4k_first_p50']=d['p50_us']
            if f[1]=='range4k_warm': r['r4k_warm_p50']=d['p50_us']; r['r4k_warm_p99']=d['p99_us']; r['r4k_cpu_us']=d['cpu_us_per']
            if f[1]=='whole': r['whole_p50_ms']=str(round(int(d['p50_us'])/1000,1)); r['whole_MBps']=d['MBps']
        elif f[0]=='F32AMP' and f[1]=='range4k_warm':
            d=kv(); n=int(d['n']) or 1
            r['units_per_read']=str(round(int(d['units'])/n,2)); r['plain_per_read']=str(int(d['plain'])//n)
        elif f[0]=='F32OPTSTAT':
            try:
                j=json.loads(f[1]); c=j.get('Canon') or {}
                r['canon_streams']=str(c.get('streams','')); r['canon_mat']=str(c.get('materialized',''))
            except Exception: pass
        elif f[0]=='F32OPTREP':
            try:
                j=json.loads(f[1]); p=j.get('Planned') or {}; c=j.get('CDCOnly') or {}
                r['plan_bytes']=str(p.get('bytes','')); r['cdconly_bytes']=str(c.get('bytes',''))
                r['plan_cold4k_us']=str(round(p.get('cold_4k_us',0))); r['plan_decoded4k']=str(round(p.get('decoded_4k',0)))
            except Exception: pass
        elif f[0]=='F32CHECK':
            d=kv(); r['check']=f"{d.get('exact')}/{d.get('reads')}:{d.get('verify_deep')}"
        elif l.startswith('--- FAIL') or l.startswith('panic'):
            r['check']='FAIL'
    print('\t'.join(r.get(c,'') for c in cols))
