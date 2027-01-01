import pathlib,json,hashlib,numpy as np
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5335/layout.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('reports=[]',1)[0],str(p),'exec'),ns)
X,Q,L,c,gens,choice,order=[ns[k] for k in ('X','Q','L','c','gens','choice','order')]
out={'source':{k:hashlib.sha256(a.tobytes()).hexdigest() for k,a in [('base',X),('query',Q),('learn',L)]},'mutations':order[:1024].tolist(),'generations':[]}
for gen,Y in enumerate(gens):
 ids=ns['ns']['ns']['assign'](Y,c);D=np.stack([np.sum((Y.astype(np.float64)-q)**2,axis=1) for q in Q]);z={'sha':hashlib.sha256(Y.tobytes()).hexdigest(),'cells':ids.tolist(),'queries':{}}
 for probe in (2,4,16):
  queries=[]
  for qi in range(len(Q)):
   cand=np.flatnonzero(np.isin(ids,choice[qi,:probe]));top=cand[np.argsort(D[qi,cand],kind='stable')[:10]]
   queries.append({'cells':choice[qi,:probe].tolist(),'rows':len(cand),'top':top.tolist(),'dist':D[qi,top].tolist()})
  z['queries'][str(probe)]=queries
 out['generations'].append(z)
(base/'5336/out/oracle.json').write_text(json.dumps(out,separators=(',',':'))+'\n')
print(len(gens),len(Q),'all sources and exact rank oracle')
