import pathlib,sys,hashlib,json,struct,random,tarfile
import pyarrow as pa,pyarrow.parquet as pq
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True,parents=True);src=pathlib.Path(sys.argv[2]).read_bytes();tar=pathlib.Path(sys.argv[3]).read_bytes();lines=src.splitlines()[2000:14000]
with tarfile.open(sys.argv[3],'r:*') as t:names=[m.name.encode() for m in t if m.isfile()]
sha16=[hashlib.sha256(x).digest()[:16] for x in names];sha32=[hashlib.sha256(x).digest() for x in lines];offsets=[];off=0
for l in lines:offsets.append(struct.pack('>Q',off));off+=len(l)+1
rows=[];errors=[]
for name,vals,width,codec,version,nullable in [('paths-sha16-sorted-v1',sorted(sha16),16,'NONE','1.0',False),('paths-sha16-shuffled-v2',random.Random(1926).sample(sha16,len(sha16)),16,'snappy','2.0',False),('lines-sha32-sorted-v2',sorted(sha32),32,'zstd','2.0',False),('lines-sha32-null-v1',[None if i%13==0 else v for i,v in enumerate(sorted(sha32))],32,'snappy','1.0',True),('offsets8-v2',offsets,8,'zstd','2.0',False),('offsets8-null-v1',[None if i%17==0 else v for i,v in enumerate(offsets)],8,'NONE','1.0',True)]:
 typ=pa.binary(width);schema=pa.schema([pa.field('value',typ,nullable=nullable)]);table=pa.Table.from_arrays([pa.array(vals,type=typ)],schema=schema);p=d/(name+'.parquet')
 try:
  pq.write_table(table,p,compression=codec,use_dictionary=False,column_encoding={'value':'DELTA_BYTE_ARRAY'},data_page_version=version,data_page_size=16384,write_batch_size=128,row_group_size=2048)
  assert pq.read_table(p).equals(table)
 except Exception as e:
  errors.append({'name':name,'error':repr(e)});continue
 h=hashlib.sha256()
 for v in vals:h.update(b'\x00' if v is None else b'\x01'+v)
 rows.append(dict(name=name,width=width,codec=codec,version=version,rows=len(vals),present=sum(v is not None for v in vals),sha256=hashlib.sha256(p.read_bytes()).hexdigest(),logical_sha256=h.hexdigest(),bytes=p.stat().st_size,source_sha256=hashlib.sha256(src).hexdigest(),tar_sha256=hashlib.sha256(tar).hexdigest(),pyarrow=pa.__version__))
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n');(d/'producer-errors.json').write_text(json.dumps(errors,indent=2)+'\n');print(len(rows),errors)
