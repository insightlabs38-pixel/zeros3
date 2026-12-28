import pathlib,sys,json,hashlib,random,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);oracle={x['id']:x for x in json.load(open(sys.argv[2]))};out=[];sources=json.load(open('studies/3118/out/result.json'))['sources'];rng=random.Random(3120)
queries=[[-120,35,-113,41],[-200,-20,-190,-10],[-119.99,35.01,-119.95,35.05],[-115,37,-114.99,37.01]]
for _ in range(80):
 x=rng.uniform(-120.1,-113.6);y=rng.uniform(34.9,40.2);w=rng.choice([.015,.05,.4,2]);h=rng.choice([.015,.08,.4,2]);queries.append([x,y,x+w,y+h])
def intersects(a,b):return a is not None and a[0]<=b[2] and a[2]>=b[0] and a[1]<=b[3] and a[3]>=b[1]
for r in sources:
 p=root/r['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==r['wire_sha'];f=pq.ParquetFile(p,arrow_extensions_enabled=False)
 if r.get('spherical'):
  assert r['geo'] is None;out.append(dict(file=r['file'],spherical=True,stats_available=False,policy='full fallback; no planar bbox assumption'));continue
 groups=[]
 for i in range(f.metadata.num_row_groups):
  g=f.read_row_group(i,columns=['id','geometry']);ids=g['id'].to_pylist();wkb=g['geometry'].to_pylist();z=[oracle[k] for k in ids]
  for a,b in zip(wkb,z):assert (None if a is None else hashlib.sha256(a).hexdigest())==b['wkb_sha']
  boxes=[a['box'] for a in z if a['box'] is not None];box=[min(x[0] for x in boxes),min(x[1] for x in boxes),max(x[2] for x in boxes),max(x[3] for x in boxes)]
  rg=f.metadata.row_group(i);c=rg.column(2);wire=c.total_compressed_size
  if r['native']:
   stat=c.to_dict()['geo_statistics'];assert stat is not None;native=[stat['xmin'],stat['ymin'],stat['xmax'],stat['ymax']];assert native==box;assert set(stat['geospatial_types'])=={a['kind'] for a in z if a['kind'] is not None}
  else:
   stat=[rg.column(k).statistics for k in range(3,7)];native=[stat[0].min,stat[1].min,stat[2].max,stat[3].max];assert native==box and all(x.null_count==len(z)-len(boxes) for x in stat)
  groups.append((z,box,wire))
 rr=[]
 for q in queries:
  selected=[i for i,(_,b,_) in enumerate(groups) if intersects(b,q)];exact=[x['id'] for z,_,_ in groups for x in z if intersects(x['box'],q)]
  got=[x['id'] for i in selected for x in groups[i][0] if intersects(x['box'],q)];assert got==exact
  rr.append(dict(query=q,selected=selected,match_count=len(exact),geometry_wire=sum(groups[i][2] for i in selected)))
 out.append(dict(file=r['file'],native=r['native'],wire=r['wire'],groups=len(groups),full_geometry_wire=sum(x[2] for x in groups),queries=rr))
# Both physical representations must agree on every decision for a fixed layout.
for idx in [0,1]:
 a,b=out[idx],out[idx+2];assert a['queries']==b['queries'] and a['full_geometry_wire']==b['full_geometry_wire']
print(json.dumps(out,indent=2))
