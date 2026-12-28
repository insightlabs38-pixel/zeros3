import pathlib,sys,json,base64,hashlib,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);out=base/'zs-pq-columns3278';rows=[]
cases=[('zs-geo-metadata3261','split-v1.1.0.parquet',[['name','geometry'],['name'],['geometry','bbox'],['bbox']]),('zs-geo-metadata3261','split-v2.0.0.parquet',[['name','geometry'],['name'],['geometry']]),('zs-pq-pandas3266','positive.parquet',[['iata','state'],['iata','latitude']]),('zs-pq-pandas3266','physical-range.parquet',[['iata','state'],['iata','latitude'],['iata','station-id']]),('zs-pq-pandas3266','multi.parquet',[['iata','state'],['iata','latitude'],['iata','region'],['iata','region','station']])]
for dr,name,sets in cases:
 f=pq.ParquetFile(base/dr/name,page_checksum_verification=True,arrow_extensions_enabled=False);t=f.read()
 for i,sel in enumerate(sets):
  p=out/f'{name}-{i}.parquet';g=pq.ParquetFile(p,page_checksum_verification=True,arrow_extensions_enabled=False);m=g.metadata.metadata;schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])));actual=g.read();expected=t.select([x for x in t.column_names if x in sel]);assert actual.equals(expected) and schema.names==expected.column_names
  row=dict(file=p.name,columns=actual.column_names,rows=actual.num_rows,sha=hashlib.sha256(p.read_bytes()).hexdigest())
  if dr.startswith('zs-geo'):
   top=m.get(b'geo');emb=(schema.metadata or {}).get(b'geo');row.update(top_geo=top is not None,embedded_geo=emb is not None,geo_copies_equal=top==emb)
   if top:
    cols=json.loads(top)['columns'];cover=cols.get('geometry',{}).get('covering',{}).get('bbox',{})
    row['covering_references_removed']=any(x[0]not in actual.column_names for x in cover.values())
   if emb:
    row['embedded_geometry_columns']=list(json.loads(emb)['columns'])
  else:
   top=m.get(b'pandas');emb=(schema.metadata or {}).get(b'pandas');row.update(top_pandas=top is not None,embedded_pandas=emb is not None,pandas_copies_equal=top==emb)
   if emb:
    pd=json.loads(emb);row['embedded_fields']=[x['field_name']for x in pd['columns']];row['embedded_index']=pd['index_columns']
   try:
    d=actual.to_pandas();row['pandas_rows']=len(d);row['pandas_columns']=list(d.columns);row['pandas_index_type']=type(d.index).__name__
   except Exception as e:row['pandas_error']=str(e)
  rows.append(row)
print(json.dumps(rows,indent=2))
