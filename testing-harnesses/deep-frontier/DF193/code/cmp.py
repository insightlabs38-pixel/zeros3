import json,sys,collections
r=collections.defaultdict(lambda: collections.defaultdict(list))
for f in sys.argv[1:]:
    for l in open(f): d=json.loads(l); r[d['mix']][d['arm']].append(d)
for m in r:
    for k in ('end','mean','wrote','cpu','read_cpu'):
        v={a:sum(x[k] for x in r[m][a])/len(r[m][a]) for a in r[m]}
        if 'pin' in v and len(v)>1: print('%-14s %-8s'%(m,k),' '.join('%s %.4g'%(a,x) for a,x in v.items()),' '.join('%s/pin %.3f'%(a,v[a]/v['pin']) for a in v if a!='pin'))
