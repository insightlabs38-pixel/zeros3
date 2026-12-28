import pathlib,sys,json,hashlib,base64,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);out=base/'zs-pq-incumbent-geo3265';rows=[]
for tag in ['v1.1.0','v2.0.0']:
 p=base/'zs-geo-metadata3261'/f'split-{tag}.parquet';f=pq.ParquetFile(p,page_checksum_verification=True,arrow_extensions_enabled=False)
 m=f.metadata.metadata;s=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])))
 for i,sel in enumerate([[],[0],[1],[1,2],[0,1,2,3,4]]):
  q=out/f'{p.name}-{i}.parquet';g=pq.ParquetFile(q,page_checksum_verification=True,arrow_extensions_enabled=False);mm=g.metadata.metadata;geo=mm[b'geo'];d=json.loads(geo)
  exp=pa.concat_tables([f.read_row_group(j)for j in sel])if sel else pa.Table.from_batches([],schema=f.schema_arrow)
  assert g.read().equals(exp)
  got=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(mm[b'ARROW:schema'])))
  assert got.equals(s.with_metadata({**s.metadata,b'geo':geo}),check_metadata=True)
  assert got.metadata[b'geo']==geo and got.field('geometry').metadata==s.field('geometry').metadata
  if len(sel)==5:assert geo==m[b'geo'] and mm[b'ARROW:schema']==m[b'ARROW:schema']
  else:assert 'bbox' not in d['columns']['geometry']
  types=d['columns']['geometry']['geometry_types']
  if len(sel)<5:
   if tag=='v1.1.0':assert types==[]
   else:assert types==({0:[],1:['MultiPolygon'],2:['Polygon'],3:['Polygon']}[i])
  rows.append(dict(file=q.name,selected=sel,rows=g.metadata.num_rows,sha=hashlib.sha256(q.read_bytes()).hexdigest(),types=types,bbox_retained='bbox'in d['columns']['geometry'],embedded_exact=True,all_original_fields=True))
print(json.dumps(rows,indent=2))
