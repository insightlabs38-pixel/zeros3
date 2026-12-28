import pathlib,sys,csv,hashlib,json,struct,pyarrow as pa,pyarrow.parquet as pq
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);assert hashlib.sha256(src.read_bytes()).hexdigest()=='caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'
with src.open() as f:points=[(float(x['latitude']),float(x['longitude'])) for x in csv.DictReader(f)][:128]
rows=[]
for i,(x,y) in enumerate(points):rows.append([None,[],[None],[[]],[[None]],[[[]]],[[[x,y],None],[]],[[[x,None,y]],None]][i%8])
type0=pa.list_(pa.field('element',pa.float64(),nullable=True));type1=pa.list_(pa.field('element',type0,nullable=True));type2=pa.list_(pa.field('element',type1,nullable=True));t=pa.table({'nested':pa.array(rows,type=type2)});p=out/'nested.parquet';pq.write_table(t,p,compression='zstd',row_group_size=32,data_page_version='2.0',use_dictionary=False,write_page_checksum=True)
f=pq.ParquetFile(p,page_checksum_verification=True);assert f.read().to_pylist()==t.to_pylist();groups=[]
for gi in range(f.metadata.num_row_groups):
 vv=f.read_row_group(gi)['nested'].to_pylist();levels=[];vals=[]
 def leaf(x,def0,rep):
  if x is None:levels.append([rep,def0]);return
  levels.append([rep,def0+1]);vals.append(struct.pack('<d',x).hex())
 def visit(x,depth,def0,rep):
  if x is None:levels.append([rep,def0]);return
  here=def0+1
  if not x:levels.append([rep,here]);return
  for i,v in enumerate(x):
   r=rep if i==0 else depth+1
   if depth==2:leaf(v,here+1,r)
   else:visit(v,depth+1,here+1,r)
 for v in vv:visit(v,0,0,0)
 groups.append(dict(rows=len(vv),levels=levels,values=vals))
print(json.dumps(dict(file=p.name,sha=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size,rows=len(rows),groups=groups,maxdef=7,maxrep=3,source=hashlib.sha256(src.read_bytes()).hexdigest()),separators=(',',':')))
