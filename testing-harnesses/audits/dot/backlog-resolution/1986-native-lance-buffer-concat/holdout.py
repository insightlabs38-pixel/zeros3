import lance,pyarrow as pa,pyarrow.parquet as pq,pathlib,hashlib,json,struct
from lance.file import LanceFileWriter,LanceFileReader
d=pathlib.Path(__file__).parent/'data';base=pathlib.Path('/tmp/zs-resume/studies/1936/data')
s=pathlib.Path('/tmp/zs-resume/studies/1980/produce.py').read_text()
exec(s[s.index('def make('):s.index('panels=[]')])
p=base/'actual-near-old.parquet';t=make(p);rows=[]
for ver in ['2.1','2.3']:
 q=d/(f'actual-near-v{ver}.lance')
 try:
  with LanceFileWriter(str(q),schema=t.schema,version=ver,max_page_bytes=16384,data_cache_bytes=65536) as w:
   for b in t.to_batches(max_chunksize=1024):w.write_batch(b)
  rr=LanceFileReader(str(q));a=rr.read_all().to_table();assert a.equals(t)
  buf=q.read_bytes();footer=struct.unpack('<QQQIIHH4s',buf[-40:]);rows.append(dict(name=q.stem,version=ver,bytes=len(buf),sha256=hashlib.sha256(buf).hexdigest(),rows=len(t),footer=list(footer[:-1])))
  print(ver,len(buf),footer)
 except Exception as e:print(ver,type(e).__name__,str(e))
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
