import pathlib,sys,json,base64,hashlib,struct
import pandas as pd,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);rows=[]
s=pathlib.Path('studies/3280/arrow-subset.py').read_text();exec(s[s.index('def subset'):s.index('# Reuse')])
s=pathlib.Path('studies/3281/arrow-rename.py').read_text();exec(s[s.index('def rename_schema'):s.index('rows=[]',s.index('def rename_schema'))])
s=pathlib.Path('studies/3269/arrow-extend.py').read_text();exec(s[s.index('def extend_arrow'):s.index('# Independent PyArrow')])
s=pathlib.Path('studies/3263/arrow-geo.py').read_text();exec(s[s.index('def rewrite'):s.index('out=[]')].replace('def rewrite(v,old,new):','def rewrite(v,old,new,keyName):').replace("==b'geo'","==keyName"))
for name in ['collision','numeric']:
 p=base/'zs-pq-pandas-rich3274'/f'{name}.parquet';f=pq.ParquetFile(p,page_checksum_verification=True);t=f.read();d=t.to_pandas();m=f.metadata.metadata;source=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])))
 keep=['station-id','iata','region','coords','detail'];rename={'station-id':'station_number','region':'region_code','detail':'details'};shown=[rename.get(x,x)for x in keep]
 for sel in [[2,3],[0,2,5],[3,1]]:
  inds=[j for i in sel for j in range(i*256,min((i+1)*256,len(d)))];expected=d.iloc[inds][keep].rename(columns=rename);old=m[b'pandas'];obj=json.loads(old);desc=obj['index_columns'][0];obj['columns']=[c for c in obj['columns']if c['field_name']in keep]
  for c in obj['columns']:
   oldname=c['field_name'];c['field_name']=rename.get(oldname,oldname)
   if c['name']==oldname:c['name']=c['field_name']
  raw=subset(m[b'ARROW:schema'],[source.names.index(x)for x in keep],set());raw=rename_schema(raw,rename)
  sourcefields=[source.field(x).with_name(rename.get(x,x))for x in keep]
  materialized=sel!=[2,3];namefield=None
  if materialized:
   namefield=desc['name']if isinstance(desc['name'],str)and desc['name']and desc['name']not in shown else '__index_level_0__'
   obj['index_columns']=[namefield];obj['columns'].append(dict(name=desc['name'],field_name=namefield,pandas_type='int64',numpy_type='int64',metadata=None));raw=extend_arrow(raw,namefield);sourcefields.append(pa.field(namefield,pa.int64(),nullable=False))
  else:
   start=desc['start']+inds[0]*desc['step'];desc['start']=start;desc['stop']=start+len(inds)*desc['step']
  new=json.dumps(obj,sort_keys=True,separators=(',',':')).encode();raw=rewrite(raw,old,new,b'pandas');schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(raw)));want=pa.schema(sourcefields,metadata={**source.metadata,b'pandas':new});assert schema.equals(want,check_metadata=True)
  actual=pa.concat_tables([f.read_row_group(i)for i in sel]).select(keep).rename_columns(shown)
  if materialized:actual=actual.append_column(pa.field(namefield,pa.int64(),nullable=False),pa.array(expected.index.to_numpy(),type=pa.int64()))
  actual=actual.replace_schema_metadata(want.metadata).to_pandas();pd.testing.assert_frame_equal(actual,expected,check_dtype=True)
  rows.append(dict(mode=name,groups=sel,kept=keep,shown=shown,materialized=materialized,index_name=expected.index.name,field_name=namefield,rows=len(expected),schema_sha=hashlib.sha256(base64.b64decode(raw)).hexdigest(),exact=True))
for tag in ['v1.1.0','v2.0.0']:
 p=base/'zs-geo-metadata3261'/f'split-{tag}.parquet';f=pq.ParquetFile(p,page_checksum_verification=True,arrow_extensions_enabled=False);m=f.metadata.metadata;source=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])))
 for sel in [[0],[1,2],[]]:
  keep=['name','geometry'];mapping={'name':'country','geometry':'geom'}
  old=m[b'geo'];geo=json.loads(old);geo['primary_column']='geom';c=geo['columns'].pop('geometry');geo['columns']={'geom':c};c.pop('bbox',None);c.pop('covering',None)
  if tag=='v1.1.0':c['geometry_types']=[]
  else:
   types=set()
   for j in sel:
    rg=f.metadata.row_group(j);z=next(rg.column(k)for k in range(rg.num_columns)if rg.column(k).path_in_schema=='geometry');types.update(z.to_dict()['geo_statistics']['geospatial_types'])
   c['geometry_types']=[{3:'Polygon',6:'MultiPolygon'}[i]for i in sorted(types)]
  new=json.dumps(geo,sort_keys=True,separators=(',',':')).encode();v=subset(m[b'ARROW:schema'],[source.names.index(x)for x in keep],set());v=rename_schema(v,mapping);v=rewrite(v,old,new,b'geo')
  s=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(v)));want=pa.schema([source.field(x).with_name(mapping[x])for x in keep],metadata={**source.metadata,b'geo':new});assert s.equals(want,check_metadata=True)
  rows.append(dict(mode=tag,groups=sel,kept=keep,shown=list(mapping.values()),types=c['geometry_types'],schema_sha=hashlib.sha256(base64.b64decode(v)).hexdigest(),exact=True))
print(json.dumps(rows,indent=2))
