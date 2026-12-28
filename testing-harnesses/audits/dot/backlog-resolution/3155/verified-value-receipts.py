import pathlib,sys,json,hashlib,struct,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);out=[]
sources=[(base/'zs-geoparquet3118',x) for x in json.load(open('studies/3118/out/result.json'))['sources'] if x['native'] and not x.get('spherical')];sources.append((base/'zs-geodim3122',json.load(open('studies/3122/out/result.json'))))
def uv(x):
 out=bytearray()
 while x>=128:out.append((x&127)|128);x>>=7
 out.append(x);return bytes(out)
for root,x in sources:
 p=root/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha'];f=pq.ParquetFile(p,arrow_extensions_enabled=False);groups=[]
 for gi in range(f.metadata.num_row_groups):
  vals=f.read_row_group(gi,columns=['geometry'])['geometry'].to_pylist();h=hashlib.sha256();l=hashlib.sha256();prev=None;n=0
  for v in vals:
   level=int(v is not None)
   if prev is None:prev=level
   if level!=prev:l.update(uv((n<<4)|prev));n=0;prev=level
   n+=1
   if v is not None:h.update(struct.pack('<I',len(v)));h.update(v)
  if n:l.update(uv((n<<4)|prev))
  groups.append(dict(group=gi,rows=len(vals),nonnull=sum(v is not None for v in vals),value_sha=h.hexdigest(),levels_sha=l.hexdigest(),geo=f.metadata.row_group(gi).column(0 if root.name=='zs-geodim3122' else 2).to_dict()['geo_statistics']))
 out.append(dict(root=root.name,file=p.name,wire_sha=x['wire_sha'],column=0 if root.name=='zs-geodim3122' else 2,groups=groups))
print(json.dumps(out,indent=2))
