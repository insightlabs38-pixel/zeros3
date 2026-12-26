import pathlib,pyarrow as pa,pyarrow.parquet as pq,struct,json,hashlib
d=pathlib.Path(__file__).parent/'data'
src=pq.read_table('/tmp/zs-resume/studies/1936/data/actual-near-old.parquet')
rows=src['size'].to_pylist()
def write(name,field,kind,values,typ):
 schema=pa.schema([pa.field(field,typ,metadata={b'PARQUET:field_id':b'7'}),pa.field('control',pa.int32(),metadata={b'PARQUET:field_id':b'9'})])
 t=pa.Table.from_arrays([pa.array(values,type=typ),pa.array([0]*len(values),type=pa.int32())],schema=schema);p=d/(name+'.parquet');pq.write_table(t,p,compression='zstd',use_dictionary=True,data_page_version='2.0',row_group_size=1024)
 b=bytearray()
 for v in values:
  if v is None:continue
  if kind=='int':v=struct.pack('<i',v)
  elif kind=='long':v=struct.pack('<q',v)
  elif kind=='string':v=v.encode()
  b+=struct.pack('<I',len(v))+v
 (d/(name+'.bin')).write_bytes(b)
 return dict(name=name,field=field,kind=kind,rows=len(values),nulls=sum(v is None for v in values),empty=sum(v in ('',b'') for v in values),sha=hashlib.sha256(p.read_bytes()).hexdigest(),stream_sha=hashlib.sha256(b).hexdigest())
r=[write('stable','size','int',rows,pa.int32()),write('renamed','size_v2','int',rows,pa.int32()),write('edit','size','int',[v if i!=26 else v+100000 for i,v in enumerate(rows)],pa.int32()),write('long','longval','long',[int(v)*10000000000 for v in rows],pa.int64()),write('utf8','txt','string',[str(v)+'β' if i%15 else None if i%30 else '' for i,v in enumerate(rows)],pa.string())]
(d/'manifest.json').write_text(json.dumps(r,indent=2)+'\n')
