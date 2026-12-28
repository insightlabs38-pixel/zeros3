import pathlib,sys,json,hashlib,base64,pandas as pd,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);root=base/'zs-pq-pandas-rich3274';out=base/'zs-pq-pandas-rich-native3276';rows=[]
for mode in ['collision','numeric']:
 p=root/(mode+'.parquet');f=pq.ParquetFile(p,page_checksum_verification=True);d=f.read().to_pandas();n=len(d);g=f.metadata.num_row_groups
 m=f.metadata.metadata;original=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])))
 for i,sel in enumerate([[],[2,3],[0,2,5],[3,1],list(range(g))]):
  expected=d.iloc[[j for k in sel for j in range(k*256,min((k+1)*256,n))]]
  q=out/f'{mode}-{i}.parquet';r=pq.ParquetFile(q,page_checksum_verification=True);got=r.read().to_pandas();pd.testing.assert_frame_equal(got,expected,check_dtype=True)
  md=r.metadata.metadata;schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(md[b'ARROW:schema'])));assert schema.metadata[b'pandas']==md[b'pandas']
  materialized=i in [2,3];want=original.append(pa.field('__index_level_0__',pa.int64(),nullable=False))if materialized else original
  assert schema.equals(want.with_metadata({**original.metadata,b'pandas':md[b'pandas']}),check_metadata=True)
  rows.append(dict(mode=mode,selected=sel,rows=got.shape[0],sha=hashlib.sha256(q.read_bytes()).hexdigest(),index_name=got.index.name,all_dtypes_exact=True,materialized=materialized,embedded_exact=True))
print(json.dumps(rows,indent=2))
