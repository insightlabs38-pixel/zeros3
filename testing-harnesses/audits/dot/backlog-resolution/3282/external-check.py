import pathlib,sys,json,base64,hashlib,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);out=base/'zs-pq-renames3282';rows=[]
cases=[('zs-geo-metadata3261','split-v1.1.0.parquet',{'name':'country','geometry':'geom','bbox':'extent'}),('zs-geo-metadata3261','split-v2.0.0.parquet',{'name':'country','geometry':'geom'}),('zs-pq-pandas3266','positive.parquet',{'iata':'airport_code','state':'region_code'}),('zs-pq-pandas3266','physical-range.parquet',{'iata':'airport_code','station-id':'ordinal'}),('zs-pq-pandas-rich3274','collision.parquet',{'station-id':'station_number','region':'region_code','detail':'details'})]
for dr,name,mapping in cases:
 p=out/name;f=pq.ParquetFile(base/dr/name,page_checksum_verification=True,arrow_extensions_enabled=False);t=f.read();x=t.rename_columns([mapping.get(k,k)for k in t.column_names])
 g=pq.ParquetFile(p,page_checksum_verification=True,arrow_extensions_enabled=False);m=g.metadata.metadata;s=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])));r=dict(file=name,sha=hashlib.sha256(p.read_bytes()).hexdigest(),expected_names=x.column_names,embedded_arrow_names=s.names,embedded_names_match=s.names==x.column_names)
 try:
  actual=g.read();r['reader_names']=actual.column_names;r['reader_exact']=actual.equals(x)
 except Exception as e:r['reader_error']=str(e)
 if b'geo'in m:
  z=json.loads(m[b'geo']);r['geo_primary']=z['primary_column'];r['geo_columns']=list(z['columns'])
 if b'pandas'in m:
  z=json.loads(m[b'pandas']);r['pandas_fields']=[x['field_name']for x in z['columns']];r['pandas_index']=z['index_columns']
  try:
   d=g.read().to_pandas();r['pandas_columns']=list(d.columns);r['pandas_index_names']=list(d.index.names)
  except Exception as e:r['pandas_error']=str(e)
 rows.append(r)
print(json.dumps(rows,indent=2))
