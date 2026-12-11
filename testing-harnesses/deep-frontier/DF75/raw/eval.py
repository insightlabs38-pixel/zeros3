import sys,json,statistics as st,collections
# usage: eval.py OUTDIR BASEARM
O,base=sys.argv[1],sys.argv[2]
rows=collections.defaultdict(lambda: collections.defaultdict(list))
for l in open(O+'/put.jsonl'):
    r=json.loads(l); c,a,_=r['label'].split('|')
    phs=r['phases']; work=[p for p in phs if p['phase'].startswith('put') or p['phase']=='delete']
    n=sum(p['ops'] for p in work) or 1
    dev_b=sum(p['disk']['SectorsW'] for p in phs if p['phase'] not in ('stop','final'))*512/n
    dev_w=sum(p['disk']['Writes'] for p in phs if p['phase'] not in ('stop','final'))/n
    stop=[p for p in phs if p['phase']=='stop'][0]
    cpu=(stop['proc']['UserS']+stop['proc']['SysS'])/n*1e3
    main=max(work,key=lambda p:p['ops'])
    m=rows[(c,a)]
    m['devB/op'].append(dev_b); m['devW/op'].append(dev_w); m['p50'].append(main['lat_ms']['p50']); m['p99'].append(main['lat_ms']['p99'])
    m['wall'].append(sum(p['wall_s'] for p in work)); m['cpu_ms/op'].append(cpu)
for l in open(O+'/foot.jsonl'):
    r=json.loads(l); c,a,_=r['label'].split('|'); rows[(c,a)]['du'].append(r['du'])
cohorts=sorted({c for c,_ in rows}, key=lambda x:['c1','c16','v4','s4k','m256','big'].index(x) if x in ['c1','c16','v4','s4k','m256','big'] else 9)
arms=sorted({a for _,a in rows})
for c in cohorts:
    b={k:st.median(v) for k,v in rows[(c,base)].items()}
    print(f"{c}: {base} " + " ".join(f"{k}={v:.4g}" for k,v in b.items()))
    for a in arms:
        if a==base or (c,a) not in rows: continue
        m={k:st.median(v) for k,v in rows[(c,a)].items()}
        print(f"   {a:10s} " + " ".join(f"{k}={m[k]/b[k]:.3f}x" for k in b if b[k]))
