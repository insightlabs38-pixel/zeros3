import pathlib,sys,json,base64,struct,hashlib,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1])
def rewrite(v,old,new):
 b=bytearray(base64.b64decode(v,validate=True));base=8 if struct.unpack_from('<I',b)[0]==0xffffffff else 4
 assert struct.unpack_from('<I',b,base-4)[0]==len(b)-base
 def u32(a):assert base<=a<=len(b)-4;return struct.unpack_from('<I',b,a)[0]
 def deref(a):v=u32(a);assert 0<v<len(b)-a;return a+v
 def field(t,id):
  v=t-struct.unpack_from('<i',b,t)[0];assert v>=base and v+4<=len(b);n,m=struct.unpack_from('<HH',b,v);at=v+4+2*id
  if at+2>v+n:return None
  x=struct.unpack_from('<H',b,at)[0]
  if not x:return None
  assert x<m and t+x<len(b);return t+x
 def string(a):
  at=deref(a);n=u32(at);assert at+4+n<len(b)and b[at+4+n]==0;return bytes(b[at+4:at+4+n])
 m=deref(base);assert b[field(m,1)]==1;s=deref(field(m,2));vec=deref(field(s,2));n=u32(vec);slots=[]
 for i in range(n):
  t=deref(vec+4+4*i);k=field(t,0);v=field(t,1)
  if string(k)==b'geo':assert v is not None and string(v)==old;slots.append(v)
 assert len(slots)==1
 at=(len(b)+3)//4*4;b+=b'\0'*(at-len(b));b+=struct.pack('<I',len(new))+new+b'\0'
 b+=b'\0'*((-len(b))%8);struct.pack_into('<I',b,slots[0],at-slots[0]);struct.pack_into('<I',b,base-4,len(b)-base)
 got=base64.b64encode(b)
 return got
out=[]
for q in sorted(base.glob('split-*.parquet')):
 f=pq.ParquetFile(q,arrow_extensions_enabled=False);meta=f.metadata.metadata;old=meta[b'geo'];original=meta[b'ARROW:schema'];s=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(original)))
 for sel in [[],[0],[1],[1,2],[0,1,2,3,4]]:
  d=json.loads(old)
  if len(sel)!=f.metadata.num_row_groups:
   c=d['columns']['geometry'];c.pop('bbox',None)
   if d['version']=='1.1.0':c['geometry_types']=[]
   else:
    types=set()
    for i in sel:
     rg=f.metadata.row_group(i);col=next(rg.column(j)for j in range(rg.num_columns)if rg.column(j).path_in_schema=='geometry');types.update(col.to_dict()['geo_statistics']['geospatial_types'])
    c['geometry_types']=[{3:'Polygon',6:'MultiPolygon'}[i]for i in sorted(types)]
  new=json.dumps(d,sort_keys=True,separators=(',',':'),ensure_ascii=False).encode()if len(sel)!=f.metadata.num_row_groups else old
  v=rewrite(original,old,new)if new!=old else original
  got=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(v)));assert got.equals(s.with_metadata({**s.metadata,b'geo':new}),check_metadata=True)
  assert got.metadata[b'geo']==new and got.field('geometry').metadata==s.field('geometry').metadata
  out.append(dict(source=q.name,selected=sel,types=d['columns']['geometry']['geometry_types'],bbox_retained='bbox'in d['columns']['geometry'],old_arrow_bytes=len(base64.b64decode(original)),new_arrow_bytes=len(base64.b64decode(v)),geo_sha=hashlib.sha256(new).hexdigest(),schema_sha=hashlib.sha256(base64.b64decode(v)).hexdigest()))
print(json.dumps(out,indent=2))
