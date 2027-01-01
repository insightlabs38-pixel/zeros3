import pathlib,json,numpy as np,heapq,gzip,hashlib
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5342/border.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('for fam,(X,Q,L) in',1)[0],str(p),'exec'),ns)
X,Q,L=ns['ns']['sift'];X=X[:4096].astype(np.uint8);Q=Q.astype(np.uint8);L=L.astype(np.uint8)
D=ns['dist'](X,X);np.fill_diagonal(D,np.iinfo(np.int64).max);QD=ns['dist'](Q,X)
centers=ns['train'](L,64);cells=ns['ns']['ns']['assign'](X.astype(np.float32),centers);ccd=ns['dist'](X,np.rint(centers).astype(np.uint8));near=np.argsort(ccd,axis=1,kind='stable')
p=json.load(open(base/'5345/out/plan.json'));blob=gzip.decompress((base/'5345/out/native-graphs.json.gz').read_bytes());sha=hashlib.sha256(blob).hexdigest();assert sha==(base/'5345/out/graph-sha256.txt').read_text().split()[0]
graphs={g['Name']:g for g in json.loads(blob)};N=len(X);full=[graphs['full']['Edges'].get(str(i),[])for i in range(N)];truth=np.argsort(QD,axis=1,kind='stable')[:,:10]
reprs={j:int(idx[np.argmin(ccd[idx,j])])for j in range(64)if len(idx:=np.flatnonzero(cells==j))};qcent=ns['dist'](Q,np.rint(centers).astype(np.uint8))
def evaluate(edges,budget):
 recall=0;work=0
 for qi in range(len(Q)):
  seeds=[]
  for j in np.argsort(qcent[qi],kind='stable'):
   if j in reprs:seeds.append(reprs[j])
   if len(seeds)==4:break
  seen=set(seeds);heap=[(int(QD[qi,v]),v)for v in seeds];heapq.heapify(heap);steps=0
  while heap and steps<budget:
   _,v=heapq.heappop(heap);steps+=1
   for w in edges[v]:
    if w not in seen:seen.add(w);heapq.heappush(heap,(int(QD[qi,w]),w))
  found=sorted(seen,key=lambda v:(QD[qi,v],v))[:10];recall+=len(set(found)&set(truth[qi]))/10;work+=len(seen)
 return recall/len(Q),work/len(Q)
reports=[]
for split in ('random','spatial'):
 side=np.asarray(p[split]);local=[]
 for i in range(N):local.append(graphs[split+('-a' if side[i]==0 else '-b')]['Edges'].get(str(i),[]))
 for kind,e in [('native-full',full),('native-fork-only',local)]:
  for budget in (32,64,128):
   recall,work=evaluate(e,budget);r={'split':split,'kind':kind,'budget':budget,'recall':recall,'mean_distances':work,'cross_pairs':0,'edges':sum(map(len,e))};reports.append(r);print(r,flush=True)
 buckets=[[np.flatnonzero((side==s)&(cells==j))for j in range(64)]for s in (0,1)]
 for probes in (4,8):
  cross=[]
  for i in range(N):
   cand=np.concatenate([buckets[1-int(side[i])][j]for j in near[i,:probes]])
   cross.append(cand[np.lexsort((cand,D[i,cand]))])
  cost=sum(map(len,cross))
  for add in (2,4,8):
   for mode in ('append','gated','prune'):
    merged=[]
    for i,l in enumerate(local):
     candidate=cross[i][:add]
     if mode=='gated' and l:
      bound=max(D[i,j]for j in l);candidate=candidate[D[i,candidate]<=bound]
     edges=list(l)+list(map(int,candidate))
     if mode=='prune':
      # Preserve total local-degree size but use nearest exact score, may harm graph diversity.
      edges=sorted(set(edges),key=lambda v:(D[i,v],v))[:max(16,len(l))]
     merged.append(edges)
    for budget in (32,64,128):
     recall,work=evaluate(merged,budget);r={'split':split,'kind':mode,'probes':probes,'added_limit':add,'budget':budget,'recall':recall,'mean_distances':work,'cross_pairs':cost,'edges':sum(map(len,merged))};reports.append(r)
    print(split,mode,probes,add,[(r['budget'],round(r['recall'],4),round(r['mean_distances'],1))for r in reports[-3:]],flush=True)
(base/'5353/out/native-merge.json').write_text(json.dumps({'native_graph_sha256':sha,'arms':reports},indent=2)+'\n')
