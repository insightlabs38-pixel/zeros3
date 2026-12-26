import lance,pyarrow as pa,pyarrow.parquet as pq,pathlib,hashlib,json,struct
from lance.file import LanceFileWriter,LanceFileReader
d=pathlib.Path(__file__).parent/'data';base=pathlib.Path('/tmp/zs-resume/studies/1936/data')
def make(p):
 a=pq.read_table(p);lines=a['line'].to_pylist()
 return pa.table({'id':pa.array(range(len(a)),type=pa.int64()),'line':a['line'],'size':a['size'],'vec':pa.array([[((v-127.5)/127.5) for v in hashlib.sha256(x).digest()[:8]] for x in lines],type=pa.list_(pa.float32(),8))})
def digest(t):
 t=t.combine_chunks();h=hashlib.sha256()
 for b in t.to_batches(max_chunksize=1024):
  for c in b.columns:
   for v in c.to_pylist():
    if isinstance(v,bytes):h.update(struct.pack('<I',len(v))+v)
    elif isinstance(v,list):h.update(struct.pack('<8f',*v))
    else:h.update(struct.pack('<q',v))
 return h.hexdigest()
panels=[]
for group in ['actual-major','actual-near']:
 for role,version,cap,rev in [('old','2.2',16384,False),('old','2.2',131072,False),('old','2.2',16384,True),('old','2.0',16384,False),('new','2.2',16384,False),('new','2.2',131072,False)]:
  p=base/(group+'-'+role+'.parquet');t=make(p)
  if rev:t=t.select(['vec','size','line','id'])
  name=f'{group}-{role}-{version}-{cap}-rev{int(rev)}';q=d/(name+'.lance')
  with LanceFileWriter(str(q),schema=t.schema,version=version,max_page_bytes=cap,data_cache_bytes=cap*4) as w:
   for b in t.to_batches(max_chunksize=1024):w.write_batch(b)
  r=LanceFileReader(str(q));m=r.metadata();out=r.read_all().to_table()
  assert out.equals(t),name
  meta=dict(global_buffers=[[x.position,x.size] for x in m.global_buffers],columns=[dict(column_buffers=[[x.position,x.size] for x in c.column_buffers],pages=[[[x.position,x.size] for x in p.buffers] for p in c.pages])for c in m.columns])
  # Actual selected column and range independent reader oracle.
  rr=LanceFileReader(str(q),columns=['id','size']);small=rr.read_range(101,73).to_table();assert small.equals(t.select(['id','size']).slice(101,73))
  panels.append(dict(name=name,group=group,version=version,role=role,max_page_bytes=cap,reverse=rev,rows=len(t),sha256=hashlib.sha256(q.read_bytes()).hexdigest(),bytes=q.stat().st_size,source_sha256=hashlib.sha256(p.read_bytes()).hexdigest(),digest=digest(t),columns_names=t.column_names,metadata=meta))
  print(name,len(t),q.stat().st_size,[len(c.pages)for c in m.columns],flush=True)
(d/'manifest.json').write_text(json.dumps(panels,indent=2)+'\n')
