# cmp.py OUTDIR SCEN... : new/base per family for each lifecycle, and geometric means
import json,sys,glob,os,math
O=sys.argv[1]
def load(d):
    L=[json.loads(l) for l in open(d+'/life.jsonl')]; q=[x for x in L if x['epoch']=='quiet']; L=[x for x in L if x['epoch']!='quiet']
    m=L[-1]['model']; return dict(mean=sum(x['auth'] for x in L)/len(L)/1e3,end=L[-1]['auth']/1e3,quiet=q[0]['auth']/1e3,cpu=sum(x['cpu'] for x in L),wr=sum(x['wr'] for x in L)/1e6,whole=sum(v[0] for v in m.values()))
K=['mean','end','quiet','cpu','wr','whole']
for sc in sys.argv[2:]:
    R=[]
    print(f"{sc:9} {'family':18}"+"".join(f"{k:>22}" for k in K))
    for d in sorted(glob.glob(f"{O}/base-{sc}-*")):
        f=d.split(f"base-{sc}-")[1]; a,b=load(d),load(d.replace('/base-','/new-')); R.append([b[k]/max(a[k],1e-9) for k in K])
        print(f"{'':9} {f:18}"+"".join(f"{a[k]:8.1f}>{b[k]:7.1f} {b[k]/max(a[k],1e-9):4.2f} " for k in K))
    print(f"{'':9} {'geometric mean':18}"+"".join(f"{math.exp(sum(math.log(r[i]) for r in R)/len(R)):21.3f} " for i in range(len(K))))
