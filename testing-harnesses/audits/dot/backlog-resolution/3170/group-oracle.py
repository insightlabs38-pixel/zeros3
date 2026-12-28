import pathlib,sys,json,hashlib,struct,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);x=json.load(open('studies/3141/out/result.json'));p=root/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha']
raw={x['wkb']:x for x in json.load(open('studies/3142/out/result.json'))}
f=pq.ParquetFile(p,arrow_extensions_enabled=False);groups=[]
def uv(x):
 b=bytearray()
 while x>=128:b.append(128|(x&127));x>>=7
 b.append(x);return bytes(b)
for gi in range(f.metadata.num_row_groups):
 vals=f.read_row_group(gi,columns=['geometry'])['geometry'].to_pylist();h=hashlib.sha256();l=hashlib.sha256();prev=None;n=0;types=set();lo=[None]*4;hi=[None]*4;empty=0
 for v in vals:
  level=int(v is not None)
  if prev is None:prev=level
  if level!=prev:l.update(uv((n<<4)|prev));n=0;prev=level
  n+=1
  if v is not None:
   h.update(struct.pack('<I',len(v)));h.update(v);g=raw[v.hex()];types.add(g['code'])
   if all(z is None for z in g['lo']):empty+=1
   for j in range(4):
    if g['lo'][j] is not None:lo[j]=g['lo'][j] if lo[j] is None else min(lo[j],g['lo'][j]);hi[j]=g['hi'][j] if hi[j] is None else max(hi[j],g['hi'][j])
 if n:l.update(uv((n<<4)|prev))
 d=f.metadata.row_group(gi).column(0).to_dict()['geo_statistics'];bounds=[z for a in zip(lo,hi) for z in a];decl=[d[k] for k in ['xmin','xmax','ymin','ymax','zmin','zmax','mmin','mmax']]
 assert bounds==decl and set(d['geospatial_types'])==types,(gi,bounds,decl)
 groups.append(dict(group=gi,rows=len(vals),nonnull=sum(v is not None for v in vals),empty=empty,value_sha=h.hexdigest(),levels_sha=l.hexdigest(),types=sorted(types),bounds=bounds))
print(json.dumps(dict(file=p.name,wire_sha=x['wire_sha'],groups=groups),indent=2))
