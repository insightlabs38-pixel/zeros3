import pathlib,sys,json,base64,hashlib,pandas as pd,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);out=base/'zs-pq-columnrename-native3289';cases=json.load(open('studies/3289/cases.json'));rows=[]
for c in cases:
 p=base/c['dir']/c['file'];f=pq.ParquetFile(p,page_checksum_verification=True,arrow_extensions_enabled=False);source=f.read();m=f.metadata.metadata;original=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])))
 sel=list(range(f.metadata.num_row_groups))if c['all']else c['groups'];cols=[k for k in source.column_names if c['columns'] is None or k in c['columns']];mapping=c['rename'];shown={k:mapping.get(k,k)for k in cols};names=list(shown.values())
 selected=pa.concat_tables([f.read_row_group(i)for i in sel])if sel else pa.Table.from_batches([],schema=f.schema_arrow);expected=selected.select(cols).rename_columns(names)
 q=out/(c['id']+'.parquet');g=pq.ParquetFile(q,page_checksum_verification=True,arrow_extensions_enabled=False);actual=g.read();md=g.metadata.metadata;schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(md[b'ARROW:schema'])))
 assert actual.select(names).equals(expected),(c['id'],names)
 fields=[original.field(k).with_name(shown[k])for k in cols]
 if c['materialized']:
  assert schema.names[:-1]==names and schema.names[-1]=='__index_level_0__';fields.append(pa.field(schema.names[-1],pa.int64(),nullable=False))
 else:assert schema.names==names
 wantmd=dict(original.metadata or {})
 if b'geo'in m:
  z=json.loads(m[b'geo']);kept={shown[k]:v for k,v in z['columns'].items()if k in shown}
  if z['primary_column']in shown:primary=shown[z['primary_column']]
  elif len(kept)==1:primary=next(iter(kept))
  else:primary=None
  if primary is None:
   assert b'geo'not in md and b'geo'not in (schema.metadata or {});wantmd.pop(b'geo',None)
  else:
   z['primary_column']=primary;z['columns']=kept
   for v in kept.values():
    cover=v.get('covering',{}).get('bbox',{})
    if any(k[0]not in shown for k in cover.values()):v.pop('covering',None)
    else:
     for k in cover.values():k[0]=shown[k[0]]
   if len(sel)!=f.metadata.num_row_groups:
    for name,v in kept.items():
     v.pop('bbox',None)
     if z['version']=='1.1.0':v['geometry_types']=[]
     else:
      source_name=next(k for k,x in shown.items()if x==name);types=set()
      for i in sel:
       rg=f.metadata.row_group(i);col=next(rg.column(j)for j in range(rg.num_columns)if rg.column(j).path_in_schema==source_name);types.update(col.to_dict()['geo_statistics']['geospatial_types'])
      v['geometry_types']=[{3:'Polygon',6:'MultiPolygon'}[k]for k in sorted(types)]
   assert json.loads(md[b'geo'])==z and schema.metadata[b'geo']==md[b'geo'],(c['id'],z,json.loads(md[b'geo']))
   wantmd[b'geo']=md[b'geo']
 if b'pandas'in m:
  pandas=json.loads(m[b'pandas']);physical={x for x in pandas['index_columns']if isinstance(x,str)};preserved=all(x in shown for x in physical)
  if preserved:
   full=source.to_pandas();indices=[];at=0
   offsets=[0]
   for i in range(f.metadata.num_row_groups):offsets.append(offsets[-1]+f.metadata.row_group(i).num_rows)
   for i in sel:indices.extend(range(offsets[i],offsets[i+1]))
   exp=full.iloc[indices][[k for k in cols if k in full.columns]].rename(columns={k:v for k,v in mapping.items()if k not in physical})
  else:exp=selected.select(cols).rename_columns(names).replace_schema_metadata(None).to_pandas()
  got=actual.to_pandas();pd.testing.assert_frame_equal(got,exp,check_dtype=True)
  p=json.loads(md[b'pandas']);assert schema.metadata[b'pandas']==md[b'pandas'];assert {v['field_name']for v in p['columns']}==set(schema.names)
  wantmd[b'pandas']=md[b'pandas']
 expectedSchema=pa.schema(fields,metadata=wantmd);assert schema.equals(expectedSchema,check_metadata=True),(c['id'],schema,expectedSchema)
 rows.append(dict(id=c['id'],source=c['file'],rows=actual.num_rows,columns=actual.column_names,sha=hashlib.sha256(q.read_bytes()).hexdigest(),all_fields_and_metadata_exact=True,materialized=c['materialized']))
print(json.dumps(rows,indent=2))
