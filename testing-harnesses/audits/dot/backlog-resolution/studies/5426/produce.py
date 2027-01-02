import gzip,json,pathlib,hashlib,struct,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(__file__).resolve().parents[2];out=pathlib.Path(__file__).parent/'out';d=pathlib.Path('/tmp/zs-dict5426-table');d.mkdir(exist_ok=True)
src=root/'fixtures/pypi4979/events.jsonl.gz';assert hashlib.sha256(src.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
events=[json.loads(l)for l in gzip.open(src)]
assert len(events)==21559
results=[]
def group_digest(rs,field,threshold):
 g={}
 for r in rs:
  v=r['v']
  if threshold is not None and (v is None or v<threshold):continue
  k=r[field];a=g.setdefault(k,[0,0,0]);a[0]+=1
  if v is not None:a[1]+=1;a[2]+=v
 h=hashlib.sha256()
 for k,a in sorted(g.items(),key=lambda x:(x[0] is not None,x[0] or '')):
  b=(k or '').encode();h.update(bytes([k is not None]));h.update(struct.pack('<I',len(b)));h.update(b);h.update(struct.pack('<qqq',*a))
 return {'groups':len(g),'rows':sum(z[0] for z in g.values()),'sha256':h.hexdigest()}
for profile in ['dict','plain','mixed-null']:
 rs=[{'project':r['project'],'filename':r['filename'],'v':r['v']} for r in events]
 if profile=='mixed-null':
  for i,r in enumerate(rs):
   if i%31==0:r['project']=None
   if i%47==0:r['v']=None
 t=pa.Table.from_pylist(rs,schema=pa.schema([pa.field('project',pa.string(),metadata={b'PARQUET:field_id':b'1'}),pa.field('filename',pa.string(),metadata={b'PARQUET:field_id':b'2'}),pa.field('v',pa.int64(),metadata={b'PARQUET:field_id':b'3'})]))
 p=d/(profile+'.parquet');pq.write_table(t,p,use_dictionary=False if profile=='plain' else ['project','filename'],compression='snappy',row_group_size=4096,data_page_size=8192,dictionary_pagesize_limit=1024 if profile=='mixed-null' else 1<<20)
 check=pq.read_table(p).to_pylist();assert check==rs
 tests=[]
 for field in ['project','filename']:
  for threshold in [None,1000000]:
   tests.append(dict(field=field,threshold=threshold,**group_digest(rs,field,threshold)))
 results.append(dict(name=p.name,bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),tests=tests))
(out/'manifest.json').write_text(json.dumps(results,indent=2)+'\n');print('profiles',len(results),pa.__version__)
