import json,sys,numpy as np,pyarrow.parquet as pq,re
d=sys.argv[1]
t=pq.read_table(d+'/wolt0.parquet',columns=['id','cafe','name','description','vector'])
ids=t['id'].to_pylist(); caf=[(json.loads(c) if c else {}) for c in t['cafe'].cast('string').to_pylist()]; nm=t['name'].to_pylist(); de=t['description'].to_pylist()
V=np.array([np.fromstring(v[1:-1],sep=',',dtype='<f8') if v else np.full(512,np.nan) for v in t['vector'].cast('string').to_pylist()]).astype('<f4')
n=len(ids); rng=np.random.default_rng(251)
with open(d+'/wolt.jsonl','w') as f:
  for i in range(n):
    c=caf[i]; loc=(c or {}).get('location') or {}
    r={'id':ids[i],'name':nm[i],'description':(de[i] or '')[:600],'cafe':c.get('slug') or '','category':(c.get('categories') or [None])[0],'rating':c.get('rating'),'lat':loc.get('lat'),'lon':loc.get('lon')}
    f.write(json.dumps(r,ensure_ascii=False)+'\n')
np.save(d+'/wolt.npy',V); print(V.shape,np.isnan(V).any(1).sum(),np.linalg.norm(V[:5],axis=1),len(set(ids)))
t=pq.read_table(d+'/arxiv0.parquet'); V=np.stack([np.asarray(x,dtype='<f4') for x in t['vector'].to_pylist()]); doi=t['DOI'].to_pylist(); ti=t['title'].to_pylist(); ids=t['id'].to_pylist()
seen=set(); keep=[]
with open(d+'/arxiv.jsonl','w') as f:
  for i in range(len(ids)):
    m=re.match(r'(?:[a-z\-A-Z.]+/)?(\d\d)(\d\d)',doi[i] or ''); 
    if not m: continue
    y=int(m[1]); y+=1900 if y>90 else 2000
    f.write(json.dumps({'id':ids[i],'title':ti[i],'doi':doi[i],'year':y,'month':int(m[2])})+'\n'); keep.append(i)
np.save(d+'/arxiv.npy',V[keep]); print(V.shape,len(keep),len(set(ids)),np.linalg.norm(V[:3],axis=1))
