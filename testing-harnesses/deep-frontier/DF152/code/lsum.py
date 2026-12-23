import json,sys,math
R={};arms=[];fs=[]
for l in open(sys.argv[1]):
    if l[0]!='{': print(l.strip()[:300]); continue
    r=json.loads(l); f=r['fams'][:34]+(' imp' if r['import'] else ' k%d'%r['keep']); R.setdefault((f,r['arm']),[]).append(r)
    if r['arm'] not in arms: arms.append(r['arm'])
    if f not in fs: fs.append(f)
K=[('mean','mean',1e3),('end','end',1e3),('quiet','quiet',1e3),('wrote','wrMB',1e6),('cpu','cpu',1),('qcpu','qcpu',1),('r4','r4ms',1),('rw','rwms',1),('c4','cold4',1),('cw','coldW',1),('turn','turn',1),('rw99','rw99',1),('rss','rssMB',1e3),('deltas','delta',1),('failed','fail',1)]
arms.sort(); b=arms[0]; g={a:{} for a in arms}
if len(sys.argv)>2: fs=[]
print('%-40s %-8s'%('','arm')+''.join('%9s'%k[1] for k in K))
for f in sorted({k[0] for k in R}):
    for a in arms:
        rs=R.get((f,a)); 
        if not rs: continue
        v=[sum(r[k[0]] for r in rs)/len(rs)/k[2] for k in K]; fs and print('%-40s %-8s'%(f,a)+''.join('%9.0f'%x if x>=100 else '%9.2f'%x for x in v))
        rb=R.get((f,b))
        if rb:
            for k,x in zip(K,v):
                y=sum(r[k[0]] for r in rb)/len(rb)/k[2]
                if x>0 and y>0: g[a].setdefault(k[1],[]).append(math.log(x/y))
for a in arms[1:]: print('%-40s %-8s'%('geomean / '+b,a)+''.join('%9.3f'%math.exp(sum(g[a].get(k[1],[0]))/max(1,len(g[a].get(k[1],[0])))) for k in K))
