import pathlib,json,numpy as np
base=pathlib.Path(__file__).resolve().parents[1]
p=base/'5326/placement.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('results=[]; data=[]',1)[0],str(p),'exec'),ns)
X,Q,L=ns['sift'];c=ns['train'](L,256);ids=ns['ns']['assign'](X,c)
choice=np.argsort(np.stack([np.sum((c.astype(np.float64)-q)**2,axis=1) for q in Q]),axis=1,kind='stable')
want={}
for probes in (4,16):
 rows=[]
 for i,q in enumerate(Q):
  cand=np.flatnonzero(np.isin(ids,choice[i,:probes]));D=np.sum((X[cand].astype(np.float64)-q)**2,axis=1);order=np.argsort(D,kind='stable')[:10]
  rows.append({'cells':choice[i,:probes].tolist(),'top':cand[order].tolist(),'distance':D[order].tolist()})
 want[str(probes)]=rows
oracle={'rows':len(X),'dim':X.shape[1],'ids':ids.tolist(),'sha':{k:ns['digest'](v) for k,v in [('base',X),('query',Q),('learn',L)]},'want':want}
(base/'5327/out/oracle.json').write_text(json.dumps(oracle,separators=(',',':'))+'\n')
print('native rerank reference plan',len(ids),len(Q),len(want))
