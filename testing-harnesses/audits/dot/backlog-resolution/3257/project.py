import pathlib,sys,tempfile,json,hashlib,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);s=pathlib.Path('studies/3250/bloom-project.py').read_text();exec(s[:s.index('import ctypes,random')])
sources=[(base/'zs-pq-bloom3254'/n,[[],[0],[3,1],[0,1,2,3]])for n in ['airport-zstd.parquet','airport-gzip.parquet']]
sources.append((base/'zs-file-reference3138'/'inline.parquet',[[0],[2,0],[0,1,2,3]]))
sources.append((base/'zs-parquet-cdc3136'/'rg262144-cdc64k-v1.parquet',[[0]]))
rows=[]
with tempfile.TemporaryDirectory(prefix='zs-parquet-proj3257-',dir='/tmp') as tmp:
 for p,ss in sources:
  for i,sel in enumerate(ss):
   q=project(p,sel,pathlib.Path(tmp)/'project.parquet');q.update(source_group=p.parent.name,file=p.parent.name+'-'+p.stem+'-'+str(i)+'.parquet')
   rows.append(q)
print(json.dumps(rows,indent=2))
