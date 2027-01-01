from pathlib import Path
import json,struct,base64,decimal,datetime,math,hashlib,sys
import pyarrow as pa,pyarrow.ipc as ipc
root=Path(sys.argv[1])
def exact(f,n):
 b=f.read(n);assert len(b)==n
 return b
def u32(f):return struct.unpack('<I',exact(f,4))[0]
def typ(x):
 t=x['Type']
 if t.startswith('decimal'):return pa.decimal128(x['Precision'],x['Scale'])
 return {'uint64':pa.uint64(),'int32':pa.int32(),'int64':pa.int64(),'uint32':pa.uint32(),'text':pa.string(),'binary':pa.binary(),'bool':pa.bool_(),'float64':pa.float64(),'float32':pa.float32(),'timestamp':pa.timestamp('us','UTC')}[t]
def compare(row,arrow,fields):
 for x in fields:
  k=x['Name'];st=arrow['__zs_state_'+str(x['id'])];v=arrow[k]
  if st==0:assert k not in row and v is None;continue
  if st==1:assert row[k] is None and v is None;continue
  assert st==2 and k in row and row[k] is not None
  w=row[k];t=x['Type']
  if t=='binary':w=base64.b64decode(w)
  elif t=='timestamp':w=datetime.datetime.fromisoformat(w)
  elif t.startswith('decimal'):w=decimal.Decimal(w)
  elif t in ('float64','float32'):
   if isinstance(w,str):w=float(w)
   if math.isnan(w):assert math.isnan(v);continue
   if w==0:assert math.copysign(1,w)==math.copysign(1,v)
  assert v==w,(k,st,v,w)
for name in ('sqlite','pypi'):
 src=root/(name+'.column');dest=root/(name+'.arrow');jpath=root/(name+'.jsonl')
 nrow=0;nb=0
 with src.open('rb') as f,jpath.open() as j,dest.open('wb') as o:
  fields=json.loads(exact(f,u32(f)))
  schema=pa.schema([pa.field(x['Name'],typ(x),metadata={b'zeros3.field_id':str(x['id']).encode(),b'zeros3.state_column':('__zs_state_'+str(x['id'])).encode()}) for x in fields]+[pa.field('__zs_state_'+str(x['id']),pa.uint8(),nullable=False) for x in fields],metadata={b'zeros3.reference_state':b'0 missing;1 null;2 present;3 unread (not emitted)'})
  with ipc.new_stream(o,schema) as writer:
   while (n:=u32(f))!=0:
    arrays=[];states=[]
    for x in fields:
     state,valid,offsets,data=[exact(f,u32(f)) for _ in range(4)]
     assert len(state)==n and len(valid)==(n+7)//8
     assert all(bool(valid[i//8]&(1<<(i%8)))==(state[i]==2) for i in range(n))
     t=typ(x)
     if pa.types.is_string(t) or pa.types.is_binary(t):bufs=[pa.py_buffer(valid),pa.py_buffer(offsets),pa.py_buffer(data)]
     else:assert not offsets;bufs=[pa.py_buffer(valid),pa.py_buffer(data)]
     a=pa.Array.from_buffers(t,n,bufs,null_count=sum(s!=2 for s in state));a.validate(full=True);arrays.append(a);states.append(pa.Array.from_buffers(pa.uint8(),n,[None,pa.py_buffer(state)]))
    batch=pa.RecordBatch.from_arrays(arrays+states,schema=schema)
    for row in batch.to_pylist():compare(json.loads(next(j)),row,fields);nrow+=1
    writer.write_batch(batch);nb+=1
  assert f.read()==b'' and not j.read()
 with dest.open('rb') as a,jpath.open() as j:
  count=0
  for batch in ipc.open_stream(a):
   for row in batch.to_pylist():compare(json.loads(next(j)),row,fields);count+=1
  assert count==nrow and not j.read()
 print(json.dumps(dict(source=name,rows=nrow,batches=nb,json_bytes=jpath.stat().st_size,column_bridge_bytes=src.stat().st_size,arrow_ipc_bytes=dest.stat().st_size,arrow_sha=hashlib.sha256(dest.read_bytes()).hexdigest(),exact=True),sort_keys=True))
