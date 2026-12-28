import pathlib,sys,json,hashlib,base64
import pandas as pd,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);rows=[]
cases=[('zs-geo-metadata3261','split-v1.1.0.parquet',[['name','geometry'],['name'],['geometry','bbox'],['bbox']]),('zs-geo-metadata3261','split-v2.0.0.parquet',[['name','geometry'],['name'],['geometry']]),('zs-pq-pandas3266','positive.parquet',[['iata','state'],['iata','latitude']]),('zs-pq-pandas3266','physical-range.parquet',[['iata','state'],['iata','latitude'],['iata','station-id']]),('zs-pq-pandas3266','multi.parquet',[['iata','state'],['iata','latitude'],['iata','region'],['iata','region','station']])]
def sha(b):return hashlib.sha256(b).hexdigest()
for dr,name,sets in cases:
 f=pq.ParquetFile(base/dr/name,page_checksum_verification=True,arrow_extensions_enabled=False);t=f.read();source=f.metadata.metadata;original=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(source[b'ARROW:schema'])))
 for cols in sets:
  kept=[x for x in t.column_names if x in cols];data=t.select(kept);md=dict(original.metadata or {});r=dict(source=name,columns=kept,rows=data.num_rows)
  if b'geo'in md:
   geo=json.loads(md[b'geo']);geo['columns']={k:v for k,v in geo['columns'].items()if k in kept}
   if geo['primary_column']not in geo['columns']:
    if len(geo['columns'])==1:geo['primary_column']=next(iter(geo['columns']))
    else:geo=None
   if geo is None:del md[b'geo'];r['geo_removed']=True
   else:
    for col in geo['columns'].values():
     cover=col.get('covering',{}).get('bbox',{})
     if any(not x or x[0]not in kept for x in cover.values()):col.pop('covering',None)
    md[b'geo']=json.dumps(geo,sort_keys=True,separators=(',',':')).encode();r.update(geo_removed=False,primary=geo['primary_column'],covering=bool(geo['columns'][geo['primary_column']].get('covering')),geo_sha=sha(md[b'geo']))
  if b'pandas'in md:
   pandas=json.loads(md[b'pandas']);indexes=pandas['index_columns'];all_physical=all(not isinstance(x,str)or x in kept for x in indexes)
   if not all_physical:pandas['index_columns']=[]
   pandas['columns']=[x for x in pandas['columns']if x['field_name']in kept]
   md[b'pandas']=json.dumps(pandas,sort_keys=True,separators=(',',':')).encode()
   actual=data.replace_schema_metadata(md).to_pandas()
   full=t.to_pandas()
   if all_physical:want=full[[x for x in kept if x in full.columns]]
   else:
    # Physical index fields deliberately omitted by the column projection;
    # retained index fields become ordinary columns when its full index is absent.
    noidx=data.replace_schema_metadata(None).to_pandas();want=noidx
   pd.testing.assert_frame_equal(actual,want,check_dtype=True)
   r.update(index_preserved=all_physical,pandas_columns=[str(x)for x in actual.columns],index_names=list(actual.index.names),pandas_sha=sha(md[b'pandas']))
  expected=pa.schema([original.field(x)for x in kept],metadata=md)
  got=pa.ipc.read_schema(pa.BufferReader(expected.serialize()))
  assert got.equals(expected,check_metadata=True)
  r['schema_sha']=sha(expected.serialize().to_pybytes());rows.append(r)
print(json.dumps(rows,indent=2))
