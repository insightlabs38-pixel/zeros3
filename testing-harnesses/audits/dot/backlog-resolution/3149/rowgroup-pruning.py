import pathlib,sys,json,hashlib,struct,random,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);anchor=pathlib.Path(sys.argv[2]);out=[];rng=random.Random(3149)
source=[(base,x) for x in json.load(open('studies/3132/out/result.json')) if x['group_size']==4096]+[(anchor,x) for x in json.load(open('studies/3147/out/result.json'))]
queries=[[-200,-10,-190,0],[-120,35,-114,41],[-119.9,35.1,-119.8,35.2]]
for _ in range(81):
 x=rng.uniform(-120.1,-114.8);y=rng.uniform(34.9,39.6);w=rng.choice([.02,.08,.4,1.5]);h=rng.choice([.02,.08,.4,1.5]);queries.append([x,y,x+w,y+h])
def box(b):
 if b is None:return None
 o='<' if b[0] else '>';kind=struct.unpack_from(o+'I',b,1)[0]
 if kind==1:pts=[struct.unpack_from(o+'dd',b,5)]
 elif kind==2:
  n=struct.unpack_from(o+'I',b,5)[0];pts=[struct.unpack_from(o+'dd',b,9+i*16) for i in range(n)]
 elif kind==3:
  assert struct.unpack_from(o+'I',b,5)[0]==1;n=struct.unpack_from(o+'I',b,9)[0];pts=[struct.unpack_from(o+'dd',b,13+i*16) for i in range(n)]
 else:raise ValueError(kind)
 return [min(x for x,y in pts),min(y for x,y in pts),max(x for x,y in pts),max(y for x,y in pts)]
def hit(a,b):return a is not None and a[0]<=b[2] and a[2]>=b[0] and a[1]<=b[3] and a[3]>=b[1]
for root,x in source:
 p=root/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha'];f=pq.ParquetFile(p,arrow_extensions_enabled=False);groups=[]
 for j in range(f.metadata.num_row_groups):
  q=f.read_row_group(j,columns=['id','geometry']);rs=[(a,box(b)) for a,b in zip(q['id'].to_pylist(),q['geometry'].to_pylist())];bs=[b for _,b in rs if b];bb=[min(z[0] for z in bs),min(z[1] for z in bs),max(z[2] for z in bs),max(z[3] for z in bs)]
  c=f.metadata.row_group(j).column(2);g=c.to_dict()['geo_statistics'];assert [g['xmin'],g['ymin'],g['xmax'],g['ymax']]==bb;groups.append((rs,bb,c.total_compressed_size))
 results=[]
 for q in queries:
  selected=[j for j,(_,bb,_) in enumerate(groups) if hit(bb,q)]
  exact=[a for rs,_,_ in groups for a,b in rs if hit(b,q)]
  exists=[a for j in selected for a,b in groups[j][0] if hit(b,q)];assert exists==exact
  results.append(dict(query=q,groups=len(selected),rows=sum(len(groups[j][0]) for j in selected),wire=sum(groups[j][2] for j in selected),matches=len(exact)))
 out.append(dict(mode=x['mode'],version=x['version'],file=x['file'],initial_groups=len(groups),geometry_wire=sum(x[2] for x in groups),total_selected_groups=sum(x['groups'] for x in results),total_selected_rows=sum(x['rows'] for x in results),total_selected_wire=sum(x['wire'] for x in results),results=results))
for version in [0,1]:
 a=[x for x in out if x['version']==version];assert all([q['matches'] for q in x['results']]==[q['matches'] for q in a[0]['results']] for x in a)
print(json.dumps(out,indent=2))
