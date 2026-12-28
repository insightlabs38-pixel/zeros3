import pathlib,json,hashlib,numpy as np,blosc2,random
p=pathlib.Path(__file__).parent;f=json.loads((p.parent/'2539/fixtures.json').read_text());sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for r in f['rows']:
 x=blosc2.open(r['path'],mode='r');assert sha(np.ascontiguousarray(x[...]).tobytes())==r['logical']
 shape=x.shape;queries=[]
 q=[('full',tuple((0,n) for n in shape)),('point',tuple((n//2,n//2+1) for n in shape))]
 rng=random.Random(2548)
 for j in range(4):q.append(('window',tuple((lo,min(n,lo+max(1,n//9)))for n in shape for lo in [rng.randrange(n)])))
 for kind,box in q:queries.append(dict(kind=kind,slices=box,sha=sha(np.ascontiguousarray(x[tuple(slice(lo,hi)for lo,hi in box)]).tobytes())))
 rows.append(dict(name=r['name'],mode=r['mode'],stage=r['stage'],path=r['path'],files=r['files'],queries=queries))
(p/'fixtures.json').write_text(json.dumps(rows,separators=(',',':'))+'\n')
print('actual source stages',len(rows),'queries',sum(len(r['queries']) for r in rows))
