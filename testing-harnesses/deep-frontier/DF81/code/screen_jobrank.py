import json,sys,collections
rows=[json.loads(l) for l in open(sys.argv[1])]
rk=collections.Counter(); njobs=collections.Counter(); regret=[]
for r in rows:
    opts=r['opts']
    jobs=collections.defaultdict(dict)
    for o in opts:
        if 'delta' not in o['l']: continue
        jobs[(tuple(o['b']),o['u'])][o['loc']]=o
    if not jobs: continue
    sel=[o for o in opts if o['sel']][0]
    njobs[len(jobs)]+=1
    if 'delta' not in sel['l']: rk['cdc/other']+=1; continue
    order=sorted(jobs, key=lambda j: min(o['bytes'] for o in jobs[j].values()))
    j=(tuple(sel['b']),sel['u'])
    if j not in jobs: rk['?']+=1; continue
    rk[order.index(j)]+=1
print('selected job rank by best bytes of job:',sorted(rk.items(),key=str))
print('jobs per target',sorted(njobs.items()))
