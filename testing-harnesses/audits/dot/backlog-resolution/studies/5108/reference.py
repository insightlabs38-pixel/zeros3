#!/usr/bin/env python3
"""Derived Parquet layout economics on exact previously decoded native columns."""
import io,hashlib,json,sys,time,math,struct,datetime,decimal,statistics,pathlib
import pyarrow as pa,pyarrow.ipc as ipc,pyarrow.parquet as pq,pyarrow.compute as pc
root=pathlib.Path('/tmp/zs-arrow5097-preflight')
class Counting(io.BytesIO):
 def __init__(self,b):super().__init__(b);self.calls=0;self.n=0
 def read(self,n=-1):
  b=super().read(n);self.n+=len(b);self.calls+=1;return b
 def readinto(self,p):
  n=super().readinto(p);self.n+=n;self.calls+=1;return n

def canonical(t):
 # Exact logical values; including float bits and explicit companion state.
 h=hashlib.sha256()
 for col in t.columns:
  for v in col.to_pylist():
   if v is None:b=b'N'
   elif isinstance(v,float):b=b'F'+struct.pack('<d',v)
   elif isinstance(v,bytes):b=b'B'+v
   else:b=(type(v).__name__+':'+str(v)).encode()
   h.update(len(b).to_bytes(8,'big'));h.update(b)
 return h.hexdigest()

def encode(t,group,codec):
 out=pa.BufferOutputStream();pq.write_table(t,out,row_group_size=group,compression=codec,use_dictionary=True,write_statistics=True,store_schema=True);return out.getvalue().to_pybytes()
def scan(b,columns,ids=None):
 f=Counting(b);p=pq.ParquetFile(f);groups=list(range(p.num_row_groups))
 if ids is not None:
  lo,hi=ids
  # id is the first physical scalar column in this source profile.
  groups=[i for i in groups if (a:=p.metadata.row_group(i).column(0).statistics) is not None and a.max>=lo and a.min<hi]
 t=p.read_row_groups(groups,columns=columns)
 if ids is not None:t=t.filter(pc.and_(pc.greater_equal(t['id'],ids[0]),pc.less(t['id'],ids[1])))
 return t,f.n,f.calls,len(groups)
def schema(t):
 fields=[]
 for f in t.schema:
  m=dict(f.metadata or {})
  if b'zeros3.field_id' in m:m[b'PARQUET:field_id']=m[b'zeros3.field_id']
  elif f.name.startswith('__zs_state_'):m[b'PARQUET:field_id']=str(100000+int(f.name.rsplit('_',1)[1])).encode()
  fields.append(f.with_metadata(m))
 return pa.Table.from_arrays(t.columns,schema=pa.schema(fields,metadata=t.schema.metadata))
def manifest(shards,source):
 return json.dumps({'source_identity':source,'shards':[[lo,n,hashlib.sha256(b).hexdigest(),len(b)] for lo,n,b in shards]},separators=(',',':')).encode()
for name in ('sqlite','pypi'):
 input=(root/(name+'.arrow')).read_bytes();pin=hashlib.sha256(input).hexdigest();t=schema(ipc.open_stream(input).read_all());base=canonical(t);ids=t['id'].to_pylist();assert ids==sorted(ids) and len(set(ids))==len(ids)
 cols=['id','length','ratio','__zs_state_4','__zs_state_7'];ranges=[None,(ids[0],ids[0]+30),(ids[len(ids)//2],ids[len(ids)//2]+50),(ids[0],ids[len(ids)//2])]
 expected=[]
 for span in ranges:
  a=t.select(cols)
  if span:a=a.filter(pc.and_(pc.greater_equal(a['id'],span[0]),pc.less(a['id'],span[1])))
  expected.append((len(a),canonical(a)))
 for group in (512,2048,8192):
  for codec in ('NONE','snappy','zstd'):
   start=time.perf_counter();b=encode(t,group,codec);ms=(time.perf_counter()-start)*1000
   f=pq.ParquetFile(io.BytesIO(b));actual=f.read();assert canonical(actual)==base
   assert all(x.metadata==y.metadata for x,y in zip(t.schema,actual.schema))
   panels=[]
   for i,span in enumerate(ranges):
    a,n,c,g=scan(b,cols,span);assert (len(a),canonical(a))==expected[i];panels.append(dict(rows=len(a),bytes=n,calls=c,groups=g))
   print(json.dumps(dict(source=name,source_arrow_sha256=pin,rows=len(t),group=group,codec=codec,whole_bytes=len(b),arrow_bytes=len(input),build_ms=ms,panels=panels,field_state_exact=True)),flush=True)
  # Independent immutable group files. Use a single fixed encoder profile
  # for every generation so a new manifest does not change unchanged bytes.
  shards=[(i,min(group,len(t)-i),encode(t.slice(i,group),group,'zstd')) for i in range(0,len(t),group)]
  base_manifest=manifest(shards,'arrow_sha256:'+pin);single=encode(t,group,'zstd')
  # Update actual metric column, preserve immutable keys and state. Dense
  # and dispersed cases operate on the same original source.
  for kind,positions in [('near20',list(range(100,120))),('scatter20',[i*len(t)//20 for i in range(20)]),('dense2048',list(range(2048)))]:
   old=t['length'].to_pylist();new=old[:]
   for i in positions:new[i]+=1
   changed=t.set_column(t.schema.get_field_index('length'),t.schema.field('length'),pa.array(new,type=pa.int32()))
   changed_whole=encode(changed,group,'zstd');next_shards=[];reused=0;written=0
   affected={i//group for i in positions}
   for j,(lo,n,b) in enumerate(shards):
    # Encode the actual changed table for every group in the reference to
    # prove exact bytes outside the changed groups, not assume determinism.
    after=encode(changed.slice(lo,n),group,'zstd');assert (after==b)==(j not in affected)
    if after==b:reused+=1
    else:written+=len(after)
    next_shards.append((lo,n,after))
   new_manifest=manifest(next_shards,'logical_sha256:'+hashlib.sha256(changed.schema.serialize().to_pybytes()+bytes.fromhex(canonical(changed))).hexdigest());actual=pa.concat_tables([pq.read_table(io.BytesIO(b)) for _,_,b in next_shards]);assert canonical(actual)==canonical(changed)
   print(json.dumps(dict(source=name,group=group,kind=kind,shards=len(shards),reused=reused,initial_shards_bytes=sum(len(b) for _,_,b in shards)+len(base_manifest),initial_single_bytes=len(single),fresh_single_bytes=len(changed_whole),incremental_shards_bytes=written+len(new_manifest),manifest_bytes=len(new_manifest),exact=True)),flush=True)
