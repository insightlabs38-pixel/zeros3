import pathlib,sys,json,hashlib,base64,struct,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1])
# Use the independently qualified replacement primitive for retained custom values.
s=pathlib.Path('studies/3263/arrow-geo.py').read_text();s=s[s.index('def rewrite'):s.index('out=[]')].replace('def rewrite(v,old,new):','def rewrite(v,old,new,keyName):').replace("==b'geo'","==keyName");exec(s)
def subset(v,keep,drop):
 b=bytearray(base64.b64decode(v,validate=True));base=8 if struct.unpack_from('<I',b)[0]==0xffffffff else 4;assert struct.unpack_from('<I',b,base-4)[0]==len(b)-base
 def u32(a):assert base<=a<=len(b)-4;return struct.unpack_from('<I',b,a)[0]
 def deref(a):d=u32(a);assert 0<d<len(b)-a;return a+d
 def field(t,i):
  vt=t-struct.unpack_from('<i',b,t)[0];n,m=struct.unpack_from('<HH',b,vt);at=vt+4+2*i
  if at+2>vt+n:return None
  d=struct.unpack_from('<H',b,at)[0];return t+d if d else None
 def vec(at):return [deref(at+4+4*i)for i in range(u32(at))]
 def compact(at,items):
  struct.pack_into('<I',b,at,len(items))
  for i,t in enumerate(items):slot=at+4+4*i;assert t>slot;struct.pack_into('<I',b,slot,t-slot)
 def string(at):
  t=deref(at);n=u32(t);assert b[t+4+n]==0;return bytes(b[t+4:t+4+n])
 msg=deref(base);assert b[field(msg,1)]==1;sc=deref(field(msg,2));fields=deref(field(sc,1));old=vec(fields);compact(fields,[old[i]for i in keep])
 md=field(sc,2)
 if md is not None:
  md=deref(md);compact(md,[t for t in vec(md)if string(field(t,0))not in drop])
 return base64.b64encode(b)
# Reuse exact semantic policy sources.
policy=pathlib.Path('studies/3279/column-metadata.py').read_text();policy=policy[policy.index('cases='):policy.index('print(json.dumps(rows')];policy=policy.replace('rows.append(r)','rows.append(r);raw=m[b"ARROW:schema"] if False else source[b"ARROW:schema"];v=subset(raw,[original.names.index(x)for x in kept],set(original.metadata or {})-set(md));\n  for key,val in md.items():\n   if key in (original.metadata or {}) and val!=original.metadata[key]:v=rewrite(v,original.metadata[key],val,key)\n  result=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(v)));assert result.equals(expected,check_metadata=True);r["raw_schema_sha"]=sha(base64.b64decode(v));r["raw_original_fields_exact"]=True')
import pandas as pd
rows=[];exec(policy)
print(json.dumps(rows,indent=2))
