import pathlib,sys,json,hashlib,base64,tempfile,pandas as pd,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);root=base/'zs-pq-pandas-rich3274';out=base/'zs-pq-pandas-rich-native3276';rows=[]
for mode in ['collision','numeric']:
 p=root/(mode+'.parquet');f=pq.ParquetFile(p,page_checksum_verification=True);d=f.read().to_pandas();n=len(d);g=f.metadata.num_row_groups
 m=f.metadata.metadata;original=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])))
 for i,sel in enumerate([[],[2,3],[0,2,5],[3,1],list(range(g))]):
  expected=d.iloc[[j for k in sel for j in range(k*256,min((k+1)*256,n))]]
  q=out/f'{mode}-{i}.parquet';r=pq.ParquetFile(q,page_checksum_verification=True);got=r.read().to_pandas();md=r.metadata.metadata;schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(md[b'ARROW:schema'])))
  want=original.append(pa.field('__index_level_0__',pa.int64(),nullable=False))if i in [2,3]else original
  assert schema.equals(want.with_metadata({**original.metadata,b'pandas':md[b'pandas']}),check_metadata=True) and schema.metadata[b'pandas']==md[b'pandas']
  exact=True;err=None
  try:pd.testing.assert_frame_equal(got,expected,check_dtype=True)
  except AssertionError as e:exact=False;err=str(e)
  row=dict(mode=mode,selected=sel,rows=len(got),sha=hashlib.sha256(q.read_bytes()).hexdigest(),all_dtypes_exact=exact,error=err,expected_categories=len(expected['region'].cat.categories),actual_categories=len(got['region'].cat.categories),embedded_exact=True)
  if not sel:
   # The ordinary producer writing an empty slice is an independent control.
   with tempfile.TemporaryDirectory()as tmp:
    x=pathlib.Path(tmp)/'empty.parquet';pq.write_table(pa.Table.from_pandas(expected,preserve_index=None),x,compression='zstd',write_page_checksum=True)
    e=pq.ParquetFile(x,page_checksum_verification=True);z=e.read().to_pandas();row.update(stock_empty_categories=len(z['region'].cat.categories),stock_empty_rowgroups=e.metadata.num_row_groups,stock_empty_dictionary=e.metadata.row_group(0).column(2).has_dictionary_page if e.metadata.num_row_groups else None)
    try:pd.testing.assert_frame_equal(z,expected,check_dtype=True);row['stock_empty_exact']=True
    except AssertionError:row['stock_empty_exact']=False
  rows.append(row)
print(json.dumps(rows,indent=2))
