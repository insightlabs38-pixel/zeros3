import gzip,json,pathlib,hashlib,struct,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(__file__).resolve().parents[2];out=pathlib.Path(__file__).parent/'out';d=pathlib.Path('/tmp/zs-page-directory5445');d.mkdir(exist_ok=True)
src=root/'fixtures/pypi4979/events.jsonl.gz';assert hashlib.sha256(src.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
events=[json.loads(l)for l in gzip.open(src)];assert len(events)==21559 and pa.__version__=='25.0.1'
schema=pa.schema([pa.field('v',pa.int64()),pa.field('t',pa.int64()),pa.field('project',pa.string()),pa.field('filename',pa.string())])
def picks(n):
 return {'first':[0], 'late':[n-1], 'cluster':list(range(n//2,min(n,n//2+64))), 'sparse':sorted(set(i*(n-1)//63 for i in range(64))), 'full':list(range(n))}
def digest(values):
 h=hashlib.sha256()
 for v in values:
  if v is None:h.update(b'\0');continue
  h.update(b'\1')
  if isinstance(v,int):h.update(struct.pack('<q',v))
  else:
   z=v.encode();h.update(struct.pack('<I',len(z)));h.update(z)
 return h.hexdigest()
manifest=[]
for profile,ver,codec,dictionary,sorted_v in [('plain-v1','1.0','snappy',False,False),('dict-v1','1.0','snappy',['project','filename'],False),('plain-v2','2.0','zstd',False,True),('mixed-v2','2.0','snappy',['project','filename'],True)]:
 rs=[{k:r[k] for k in schema.names}for r in events]
 if sorted_v:rs.sort(key=lambda x:x['v'])
 for i,r in enumerate(rs):
  if i%97==0:r['v']=None
  if i%89==0:r['project']=None
 p=d/(profile+'.parquet');table=pa.Table.from_pylist(rs,schema=schema)
 pq.write_table(table,p,use_dictionary=dictionary,compression=codec,row_group_size=8192,data_page_size=1024,write_batch_size=64,dictionary_pagesize_limit=1024 if profile=='mixed-v2' else 1<<20,data_page_version=ver,write_page_index=True,write_page_checksum=True)
 check=pq.read_table(p).to_pylist();assert check==rs
 reader=pq.ParquetFile(p);tests=[]
 for g in range(reader.num_row_groups):
  rr=reader.read_row_group(g).to_pylist()
  for field in schema.names:
   for mode,ids in picks(len(rr)).items():
    tests.append(dict(group=g,field=field,mode=mode,rows=len(rr),sha256=digest([rr[i][field] for i in ids])))
 manifest.append(dict(file=p.name,size=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),tests=tests))
(out/'manifest.json').write_text(json.dumps(manifest,indent=2)+'\n');print('actual files',len(manifest),'tests',sum(len(m['tests'])for m in manifest),pa.__version__)
