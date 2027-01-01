#!/usr/bin/env python3
"""Independent nested shape/state/ID reference on pinned Parquet fixtures."""
from dataclasses import dataclass,replace
from collections import Counter,defaultdict
import pathlib,json,hashlib,struct,zlib,io,math,copy
import pyarrow as pa,pyarrow.parquet as pq
R=pathlib.Path(__file__).resolve().parent
MISSING=object()
@dataclass(frozen=True)
class Node:
 id:int; name:str; kind:str; children:tuple=(); typ:object=None

def schema_node(field, ids):
 i=next(ids);t=field.type
 if pa.types.is_struct(t): return Node(i,field.name,'struct',tuple(schema_node(x,ids) for x in t))
 if pa.types.is_map(t): return Node(i,field.name,'map',(schema_node(t.key_field,ids),schema_node(t.item_field,ids)))
 if pa.types.is_list(t) or pa.types.is_large_list(t): return Node(i,field.name,'list',(schema_node(t.value_field,ids),))
 return Node(i,field.name,'scalar',typ=t)

def scalar(n,v):
 t=n.typ
 if pa.types.is_integer(t):return int(v).to_bytes(t.bit_width//8,'little',signed=pa.types.is_signed_integer(t))
 if pa.types.is_boolean(t):return bytes([int(v)])
 if pa.types.is_floating(t):return struct.pack('<f' if t.bit_width==32 else '<d',v)
 if pa.types.is_string(t) or pa.types.is_large_string(t):return v.encode('utf8')
 if pa.types.is_binary(t) or pa.types.is_large_binary(t):return bytes(v)
 if pa.types.is_timestamp(t):return (v if isinstance(v,int) else pa.scalar(v,type=t).cast(pa.int64()).as_py()).to_bytes(8,'little',signed=True)
 raise ValueError(f'unsupported scalar {t}')

def arrow_value(n,s):
 if not s.is_valid:return None
 if n.kind=='struct':return {c.name:arrow_value(c,s[c.name]) for c in n.children}
 if n.kind=='list':return [arrow_value(n.children[0],x) for x in s.values]
 if n.kind=='map':return [(arrow_value(n.children[0],x[0]),arrow_value(n.children[1],x[1])) for x in s.values]
 if pa.types.is_timestamp(n.typ):return s.cast(pa.int64()).as_py()
 return s.as_py()

def normalize(n,v):
 if v is MISSING:return (0,)
 if v is None:return (1,)
 if n.kind=='struct':return (2,tuple((c.id,normalize(c,v.get(c.name,MISSING))) for c in sorted(n.children,key=lambda c:c.id)))
 if n.kind=='list':return (2,tuple(normalize(n.children[0],e) for e in v))
 if n.kind=='map':return (2,tuple((normalize(n.children[0],k),normalize(n.children[1],x)) for k,x in v))
 return (2,scalar(n,v))

def uv(n):
 assert n>=0;out=bytearray()
 while n>=128:out.append((n&127)|128);n>>=7
 out.append(n);return bytes(out)
def read_uv(r):
 x=0
 for i in range(10):
  b=r.read(1);assert len(b)==1;x|=(b[0]&127)<<(7*i)
  if b[0]<128:return x
 raise ValueError('overlong varint')
def write_node(n,v,stream):
 stream(n.id,b's',bytes([v[0]]))
 if v[0]!=2:return
 body=v[1]
 if n.kind=='struct':
  for c,(id,x) in zip(sorted(n.children,key=lambda c:c.id),body):assert id==c.id;write_node(c,x,stream)
 elif n.kind in ('list','map'):
  stream(n.id,b'n',uv(len(body)))
  for x in body:
   if n.kind=='list':write_node(n.children[0],x,stream)
   else:
    for c,y in zip(n.children,x):write_node(c,y,stream)
 else:stream(n.id,b'n',uv(len(body)));stream(n.id,b'v',body)
def read_node(n,get):
 b=get(n.id,b's').read(1);assert len(b)==1 and b[0] in (0,1,2);state=b[0]
 if state!=2:return (state,)
 if n.kind=='struct':return (2,tuple((c.id,read_node(c,get)) for c in sorted(n.children,key=lambda c:c.id)))
 count=read_uv(get(n.id,b'n'))
 if n.kind=='list':return (2,tuple(read_node(n.children[0],get) for _ in range(count)))
 if n.kind=='map':return (2,tuple(tuple(read_node(c,get) for c in n.children) for _ in range(count)))
 b=get(n.id,b'v').read(count);assert len(b)==count;return (2,b)

def renamed(n):return replace(n,name=f'id_{n.id}',children=tuple(renamed(c) for c in (reversed(n.children) if n.kind=='struct' else n.children)))
def walk_names(n,v):
 if v[0]!=2:return None if v[0]==1 else MISSING
 if n.kind=='struct':
  d=dict(v[1]);return {c.name:walk_names(c,d[c.id]) for c in n.children if d[c.id][0]!=0}
 if n.kind=='list':return [walk_names(n.children[0],x) for x in v[1]]
 if n.kind=='map':return [(walk_names(n.children[0],a),walk_names(n.children[1],b)) for a,b in v[1]]
 return v[1] # canonical typed scalar bytes; not a physical bitstream claim

def check(name,root,values):
 expected=[normalize(root,x) for x in values];row=io.BytesIO();streams=defaultdict(bytearray);states=Counter()
 def wr(i,k,b):row.write(b);streams[i,k].extend(b);states.update([b[0]]) if k==b's' else None
 for v in expected:write_node(root,v,wr)
 wire=row.getvalue();rd=io.BytesIO(wire);r=[read_node(root,lambda *_:rd) for _ in expected];assert r==expected and rd.read()==b''
 # Frame directory stores stable field ID, stream kind and exact length.
 # No external dictionary or names accepted as identity.
 directory=io.BytesIO();directory.write(uv(len(streams)))
 for (i,k),b in sorted(streams.items()):directory.write(uv(i)+k+uv(len(b))+b)
 data=directory.getvalue();d=io.BytesIO(data);parsed={}
 for _ in range(read_uv(d)):
  i=read_uv(d);k=d.read(1);assert k in (b's',b'n',b'v') and (i,k) not in parsed;n=read_uv(d);b=d.read(n);assert len(b)==n;parsed[i,k]=io.BytesIO(b)
 assert d.read()==b'';ren=renamed(root)
 got=[read_node(ren,lambda i,k:parsed[i,k]) for _ in expected];assert got==expected and all(p.read()==b'' for p in parsed.values())
 # Renamed/reordered schema projects by ID, not source names. Confirm every
 # source value has the same canonical scalar/shape state under inverse names.
 assert [walk_names(root,x) for x in got]==[walk_names(root,x) for x in expected]
 return dict(name=name,rows=len(values),states={str(k):states[k] for k in (0,1,2)},streams=len(streams),row_bytes=len(wire),vertical_bytes=len(data),row_zlib=len(zlib.compress(wire)),vertical_zlib=len(zlib.compress(data)),replay_sha256=hashlib.sha256(wire).hexdigest(),exact=True)

import itertools
for line in (R/'out/source.jsonl').read_text().splitlines():
 src=json.loads(line);p=pathlib.Path('/tmp/zs-nested5106')/src['name'];b=p.read_bytes();assert len(b)==src['size'] and hashlib.sha256(b).hexdigest()==src['sha256']
 pf=pq.ParquetFile(p);declared=sum(pf.metadata.row_group(i).total_byte_size for i in range(pf.metadata.num_row_groups))
 if declared>16<<20:
  print(json.dumps(dict(name=src["name"],rows=pf.metadata.num_rows,declared_uncompressed=declared,physical_bytes=len(b),status="not_materialized_reference_budget")),flush=True);continue
 tab=pf.read();tab.validate(full=True);ids=iter(range(1,1000000));root=Node(0,'root','struct',tuple(schema_node(f,ids) for f in tab.schema));print(json.dumps(check(src['name'],root,[{c.name:arrow_value(c,tab.column(i)[j]) for i,c in enumerate(root.children)} for j in range(tab.num_rows)])))
# Deliberately separate source values from missing/null/empty semantic controls.
root=Node(0,'root','struct',(Node(1,'outer','list',(Node(2,'element','struct',(Node(3,'scalar','scalar',typ=pa.int64()),Node(4,'items','list',(Node(5,'string','scalar',typ=pa.string()),)))),)),))
controls=[{}, {'outer':None},{'outer':[]},{'outer':[None]},{'outer':[{}]},{'outer':[{'scalar':None,'items':None}]},{'outer':[{'scalar':2,'items':[]}]},{'outer':[{'scalar':3,'items':[None,'']}]},{'outer':[{'scalar':4,'items':['x']},{'items':None}]}]
print(json.dumps(check('explicit_missing_null_empty_controls',root,controls)))
