import json,sys,subprocess,numpy as np,time
W,DATA=sys.argv[1:3]; V=np.load(DATA+'.npy'); n,dim=V.shape; rng=np.random.default_rng(7)
ID=json.load(open(W+'/ids.json'))['id']; g=json.load(open(W+'/ids.json'))['gens'][-1]
x=json.loads(subprocess.run(['./z3','vectors','index-build','-store',W+'/T',ID,'-field','emb','-gen',str(g)],capture_output=True,text=True).stdout)
rows=[json.loads(l) for l in open(DATA+'.jsonl')]; M=V.astype('f8'); sq=(M*M).sum(1)
p=rng.choice(n,(200,2),False); un=lambda X:(X/np.linalg.norm(X,axis=1,keepdims=True)).astype('f4')
S={'moved':V[p[:,0]]+rng.normal(0,.01,(200,dim)).astype('f4'),'between':((V[p[:,0]]+V[p[:,1]])/2).astype('f4'),'noise':un(rng.normal(0,1,(200,dim)))}
for w,Q in S.items():
  kth=[np.partition(sq-2*(M@q)+q@q,9)[9] for q in Q.astype('f8')]; np.save('qq.npy',Q)
  for mode in ('approx','auto'):
    r=subprocess.run(['./z3','vectors','query','-store',W+'/T',ID,'-field','emb','-vectors','qq.npy','-k','10','-gen',str(g),'-mode',mode,'-select',next(iter(rows[0]))],capture_output=True,text=True); st=json.loads(r.stderr.splitlines()[-1])['stats']
    hit=sum(h['distance']<=kth[h['query']]+1e-7 for h in map(json.loads,r.stdout.splitlines()))
    print(W,w,mode,'recall',hit/2000,'promised',st.get('recall_measured'),'widened',st.get('widened'),'exact',st.get('exact_instead'),'compared',st['compared']//200,'ms',st['find_ms']/200)
