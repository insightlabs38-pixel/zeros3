import pathlib,sys,json,base64,struct,hashlib
import pandas as pd,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1])
s=pathlib.Path('studies/3263/arrow-geo.py').read_text();exec(s[s.index('def rewrite'):s.index('out=[]')].replace('def rewrite(v,old,new):','def rewrite(v,old,new,keyName):').replace("==b'geo'","==keyName"))
def rename_schema(v,mapping):
 b=bytearray(base64.b64decode(v,validate=True));base=8 if struct.unpack_from('<I',b)[0]==0xffffffff else 4;assert struct.unpack_from('<I',b,base-4)[0]==len(b)-base
 def u32(a):return struct.unpack_from('<I',b,a)[0]
 def deref(a):d=u32(a);assert 0<d<len(b)-a;return a+d
 def field(t,i):
  vt=t-struct.unpack_from('<i',b,t)[0];n,m=struct.unpack_from('<HH',b,vt);at=vt+4+2*i
  if at+2>vt+n:return None
  d=struct.unpack_from('<H',b,at)[0];return t+d if d else None
 def string(at):
  t=deref(at);n=u32(t);assert b[t+4+n]==0;return bytes(b[t+4:t+4+n]).decode()
 msg=deref(base);assert b[field(msg,1)]==1;sc=deref(field(msg,2));vec=deref(field(sc,1));n=u32(vec);seen=set()
 for i in range(n):
  t=deref(vec+4+4*i);slot=field(t,0);name=string(slot)
  if name not in mapping:continue
  seen.add(name);raw=mapping[name].encode();at=(len(b)+3)//4*4;b+=b'\0'*(at-len(b));b+=struct.pack('<I',len(raw))+raw+b'\0';struct.pack_into('<I',b,slot,at-slot)
 assert seen==set(mapping);b+=b'\0'*((-len(b))%8);struct.pack_into('<I',b,base-4,len(b)-base)
 return base64.b64encode(b)
rows=[]
for dr,name,mapping in [
 ('zs-geo-metadata3261','split-v1.1.0.parquet',{'name':'country','geometry':'geom','bbox':'extent'}),
 ('zs-geo-metadata3261','split-v2.0.0.parquet',{'name':'country','geometry':'geom'}),
 ('zs-pq-pandas3266','positive.parquet',{'iata':'airport_code','state':'region_code'}),
 ('zs-pq-pandas3266','physical-range.parquet',{'iata':'airport_code','station-id':'ordinal'}),
 ('zs-pq-pandas-rich3274','collision.parquet',{'station-id':'station_number','region':'region_code','detail':'details'})
]:
 f=pq.ParquetFile(base/dr/name,page_checksum_verification=True,arrow_extensions_enabled=False);m=f.metadata.metadata;t=f.read();raw=m[b'ARROW:schema'];orig=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(raw)));md=dict(orig.metadata or {})
 v=rename_schema(raw,mapping);r=dict(file=name,mapping=mapping)
 if b'geo'in md:
  g=json.loads(md[b'geo']);g['primary_column']=mapping.get(g['primary_column'],g['primary_column']);g['columns']={mapping.get(k,k):x for k,x in g['columns'].items()}
  for c in g['columns'].values():
   for path in c.get('covering',{}).get('bbox',{}).values():path[0]=mapping.get(path[0],path[0])
  old=md[b'geo'];md[b'geo']=json.dumps(g,sort_keys=True,separators=(',',':')).encode();v=rewrite(v,old,md[b'geo'],b'geo');r['geo_primary']=g['primary_column']
 if b'pandas'in md:
  p=json.loads(md[b'pandas']);indexes=p['index_columns'];physical={x for x in indexes if isinstance(x,str)}
  p['index_columns']=[mapping.get(x,x)if isinstance(x,str)else x for x in indexes]
  for c in p['columns']:
   oldname=c['field_name'];c['field_name']=mapping.get(oldname,oldname)
   if oldname not in physical and c['name']==oldname:c['name']=c['field_name']
  old=md[b'pandas'];md[b'pandas']=json.dumps(p,sort_keys=True,separators=(',',':')).encode();v=rewrite(v,old,md[b'pandas'],b'pandas')
  target=t.rename_columns([mapping.get(x,x)for x in t.column_names]).replace_schema_metadata(md).to_pandas();expected=t.to_pandas().rename(columns={k:z for k,z in mapping.items()if k not in physical})
  pd.testing.assert_frame_equal(target,expected,check_dtype=True);r['pandas_index_names']=list(target.index.names)
 expected=pa.schema([x.with_name(mapping.get(x.name,x.name))for x in orig],metadata=md)
 got=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(v)));assert got.equals(expected,check_metadata=True)
 r.update(schema_sha=hashlib.sha256(base64.b64decode(v)).hexdigest(),original_types_and_field_metadata_exact=True);rows.append(r)
print(json.dumps(rows,indent=2))
