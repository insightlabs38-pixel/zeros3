import pathlib,sys,hashlib,json,struct,random,tarfile
import pyarrow as pa,pyarrow.parquet as pq
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True,parents=True);src=pathlib.Path(sys.argv[2]).read_bytes();tar=pathlib.Path(sys.argv[3]).read_bytes()
with tarfile.open(sys.argv[3],'r:*') as t: sizes=[m.size for m in t if m.isfile()]
lines=src.splitlines(keepends=True)[2000:14000]
offs=[];off=0
for l in lines: offs.append(off);off+=len(l)
w32=[x[0] for x in struct.iter_unpack('<i',src[100000:148000])]
w64=[x[0] for x in struct.iter_unpack('<q',src[200000:296000])]
rows=[];errors=[]
for name,vals,typ,codec,version,nullable in [
 ('sizes-sorted-i32-v1',sorted(sizes),pa.int32(),'NONE','1.0',False),
 ('sizes-shuffled-i32-v2',random.Random(1925).sample(sizes,len(sizes)),pa.int32(),'zstd','2.0',False),
 ('source-word-null-i32-v1',[None if i%13==0 else v for i,v in enumerate(w32)],pa.int32(),'snappy','1.0',True),
 ('source-words-i64-v2',w64,pa.int64(),'snappy','2.0',False),
 ('line-offsets-i64-v2',offs,pa.int64(),'zstd','2.0',False),
 ('overflow-i32-v1',[-2**31,2**31-1,0,-1,1]*2000,pa.int32(),'NONE','1.0',False),
 ('overflow-i64-v2',[-2**63,2**63-1,0,-1,1]*2000,pa.int64(),'zstd','2.0',False)]:
 schema=pa.schema([pa.field('value',typ,nullable=nullable)]);table=pa.Table.from_arrays([pa.array(vals,type=typ)],schema=schema);p=d/(name+'.parquet')
 try:
  pq.write_table(table,p,compression=codec,use_dictionary=False,column_encoding={'value':'DELTA_BINARY_PACKED'},data_page_version=version,data_page_size=16384,write_batch_size=128,row_group_size=2048)
  assert pq.read_table(p).equals(table)
 except Exception as e:
  errors.append({'name':name,'error':repr(e)});continue
 h=hashlib.sha256();fmt='<i' if typ==pa.int32() else '<q'
 for v in vals:
  if v is None:h.update(b'\x00')
  else:h.update(b'\x01'+struct.pack(fmt,v))
 rows.append(dict(name=name,width=4 if typ==pa.int32() else 8,codec=codec,version=version,rows=len(vals),present=sum(v is not None for v in vals),sha256=hashlib.sha256(p.read_bytes()).hexdigest(),logical_sha256=h.hexdigest(),bytes=p.stat().st_size,source_sha256=hashlib.sha256(src).hexdigest(),tar_sha256=hashlib.sha256(tar).hexdigest(),pyarrow=pa.__version__,controlled_overflow=name.startswith('overflow')))
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n');(d/'producer-errors.json').write_text(json.dumps(errors,indent=2)+'\n');print(len(rows),errors)
