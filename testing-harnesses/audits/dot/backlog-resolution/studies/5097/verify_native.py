from pathlib import Path
import json,sys,decimal,datetime,math,base64,hashlib
import pyarrow as pa,pyarrow.ipc as ipc
root=Path(sys.argv[1]);jsonroot=Path(sys.argv[2])
for name in ("sqlite","pypi"):
 p=root/(name+".arrow");jpath=jsonroot/(name+".jsonl")
 n=nb=0
 with p.open("rb") as f,jpath.open() as j:
  stream=ipc.open_stream(f);schema=stream.schema
  fields=[]
  for field in schema:
   if not field.metadata or b"zeros3.field_id" not in field.metadata:continue
   st=field.metadata[b"zeros3.state_column"].decode();assert schema.field(st).type==pa.uint8() and not schema.field(st).nullable
   fields.append((field.name,field.type,st))
  assert len(fields)==11
  for batch in stream:
   batch.validate(full=True);nb+=1
   for a in batch.to_pylist():
    row=json.loads(next(j))
    for k,t,st in fields:
     state=a[st];v=a[k]
     if state==0:assert k not in row and v is None;continue
     if state==1:assert k in row and row[k] is None and v is None;continue
     assert state==2 and k in row and row[k] is not None
     expected=row[k]
     if pa.types.is_binary(t):expected=base64.b64decode(expected)
     elif pa.types.is_timestamp(t):expected=datetime.datetime.fromisoformat(expected)
     elif pa.types.is_decimal(t):expected=decimal.Decimal(expected)
     elif pa.types.is_floating(t):
      expected=float(expected)
      if math.isnan(expected):assert math.isnan(v);continue
      if expected==0:assert math.copysign(1,expected)==math.copysign(1,v)
     assert v==expected,(k,state,t,v,expected)
    n+=1
  assert not j.read()
 assert n=={"sqlite":16000,"pypi":21559}[name]
 print(json.dumps(dict(source=name,rows=n,batches=nb,arrow_bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),exact=True,pyarrow=pa.__version__),sort_keys=True))
# Optional native control files: unique companion names, projection metadata and zero-column count.
if (root/"control.arrow").exists():
 with ipc.open_stream(root/"control.arrow") as r:
  schema=r.schema;rows=[];batches=0
  for batch in r:
   batch.validate(full=True);assert batch.num_rows==1;batches+=1;rows.extend(batch.to_pylist())
  assert batches==2
  assert schema.names[0]=="__zs_state_1" and schema.names[1]=="id" and schema.names[0]!=schema.names[2]
  assert len(set(schema.names))==4
  for f in [schema.field(i) for i in range(2)]:
   state=f.metadata[b"zeros3.state_column"].decode();assert state not in schema.names[:2] and schema.field(state).type==pa.uint8()
  assert len(rows)==2
  assert rows[0]["id"]==0 and rows[1]["id"]==1
  st=schema.field(0).metadata[b"zeros3.state_column"].decode();assert rows[0][st]==0 and rows[1][st]==1
  print(json.dumps(dict(control="collision_state_names",rows=len(rows),names=schema.names,exact=True),sort_keys=True))
 with ipc.open_stream(root/"empty.arrow") as r:
  rows=sum(b.num_rows for b in r);assert len(r.schema)==0 and rows==2
  print(json.dumps(dict(control="zero_field_projection",rows=rows,exact=True),sort_keys=True))
