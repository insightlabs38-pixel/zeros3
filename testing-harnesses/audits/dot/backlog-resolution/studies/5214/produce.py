from pathlib import Path
from fastavro import reader,writer,schemaless_writer
from io import BytesIO
import hashlib, json,sys,zipfile
target=Path(sys.argv[1]);target.mkdir(parents=True,exist_ok=True);out=Path("studies/5214/out")
sources={'scale':Path('/tmp/zs-iceberg5195/scale/scale_v3/metadata'),'typed':Path('/tmp/zs-iceberg5195/promoted/typed_v3/metadata')}
receipts=[]
def row_digest(rows,schema):
 h=hashlib.sha256();lengths=0
 for row in rows:
  b=BytesIO();schemaless_writer(b,schema,row);p=b.getvalue()
  h.update(len(p).to_bytes(8,'little'));h.update(p);lengths+=len(p)
 return h.hexdigest(),lengths
for label,src in sources.items():
 m=json.loads((src/(src/'current.txt').read_text().strip()).read_text())
 lists={Path(s['manifest-list']).name for s in m['snapshots']}
 manifests=set()
 for f in lists:
  with (src/f).open('rb') as o:manifests.update(Path(x['manifest_path']).name for x in reader(o))
 for codec in ('null','snappy','zstandard'):
  d=target/label/codec;d.mkdir(parents=True,exist_ok=True);sizes={}
  for names,islist in [(manifests,False),(lists,True)]:
   for name in sorted(names):
    with (src/name).open('rb') as o:
     rd=reader(o);rows=list(rd);schema=rd.writer_schema;metadata={k:v for k,v in rd.metadata.items() if k not in ('avro.codec','avro.schema')}
    if islist:
     for row in rows:row['manifest_length']=sizes[Path(row['manifest_path']).name]
    b=BytesIO();sync=hashlib.sha256((label+'/'+codec+'/'+name).encode()).digest()[:16]
    writer(b,schema,rows,codec=codec,metadata=metadata,sync_interval=4096,sync_marker=sync)
    p=d/name;p.write_bytes(b.getvalue());sizes[name]=p.stat().st_size
    with p.open('rb') as f:
     check=reader(f);observed=list(check);assert check.codec==codec
     # NaNs compare unequal as Python objects; use exact serialized row sequence.
     digest,n=row_digest(rows,schema);assert row_digest(observed,check.writer_schema)==(digest,n)
    receipts.append(dict(path=str(p.relative_to(target)),codec=codec,rows=len(rows),decoded_bytes=n,digest=digest,bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest()))
(out/'oracle.json').write_text(json.dumps(receipts,indent=2)+'\n')
with zipfile.ZipFile(out/'actual-transcodes.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
 for row in receipts:
  i=zipfile.ZipInfo(row['path'],date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,(target/row['path']).read_bytes())
print('actual',len(receipts),'files',sum(x['rows'] for x in receipts),'rows',sum(x['decoded_bytes'] for x in receipts),'decoded bytes','archive',hashlib.sha256((out/'actual-transcodes.zip').read_bytes()).hexdigest())
