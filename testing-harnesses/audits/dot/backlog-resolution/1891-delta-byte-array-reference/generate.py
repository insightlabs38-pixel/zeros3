import pathlib,sys,hashlib,json,struct,random,tarfile
import pyarrow as pa,pyarrow.parquet as pq
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True,parents=True);src=pathlib.Path(sys.argv[2]).read_bytes()
lines=[s.encode() for s in src.decode().splitlines()[2000:14000]]
with tarfile.open(sys.argv[3],'r:*') as t: names=sorted(m.name.encode() for m in t)
rows=[]
for name,vals,codec,version,nullable in [
 ('lines-sorted-v1',sorted(lines), 'NONE','1.0',False),
 ('lines-order-v2',lines,'snappy','2.0',False),
 ('paths-sorted-v1',names,'zstd','1.0',False),
 ('paths-null-v2',[None if i%17==0 else v for i,v in enumerate(names)],'zstd','2.0',True),
 ('lines-null-v1',[None if i%13==0 else v for i,v in enumerate(sorted(lines))],'snappy','1.0',True),
 ('paths-shuffled-v2',random.Random(1891).sample(names,len(names)),'NONE','2.0',False)]:
 schema=pa.schema([pa.field('value',pa.binary(),nullable=nullable)])
 table=pa.Table.from_arrays([pa.array(vals,type=pa.binary())],schema=schema)
 p=d/(name+'.parquet');pq.write_table(table,p,compression=codec,use_dictionary=False,column_encoding={'value':'DELTA_BYTE_ARRAY'},data_page_version=version,data_page_size=16384,write_batch_size=128,row_group_size=2048)
 assert pq.read_table(p).equals(table)
 h=hashlib.sha256()
 for v in vals:
  if v is None: h.update(b'\x00')
  else:h.update(b'\x01'+struct.pack('<I',len(v))+v)
 rows.append(dict(name=name,codec=codec,version=version,rows=len(vals),present=sum(v is not None for v in vals),sha256=hashlib.sha256(p.read_bytes()).hexdigest(),logical_sha256=h.hexdigest(),bytes=p.stat().st_size,source_sha256=hashlib.sha256(src).hexdigest(),tar_sha256=hashlib.sha256(pathlib.Path(sys.argv[3]).read_bytes()).hexdigest(),pyarrow=pa.__version__))
 print(rows[-1])
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
