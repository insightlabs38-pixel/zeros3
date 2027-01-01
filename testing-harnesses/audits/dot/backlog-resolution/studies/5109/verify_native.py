from pathlib import Path
import json,sys,decimal,datetime,math,base64,hashlib
import pyarrow as pa,pyarrow.parquet as pq
root=Path(sys.argv[1])
for name in ('sqlite','pypi'):
 for codec in ('none','snappy','zstd'):
  p=root/f'{name}.{codec}.parquet';jpath=root/(name+'.jsonl');f=pq.ParquetFile(p);schema=f.schema_arrow;meta=schema.metadata;assert len(meta[b'zeros3.commitment'])==64 and len(meta[b'zeros3.schema_hash'])==64
  fields=json.loads(meta[b'zeros3.fields']);assert len(fields)==11 and len({x['id'] for x in fields})==11
  for x in fields:
   field=schema.field(x['name']);assert field.metadata[b'PARQUET:field_id']==str(x['id']).encode();assert schema.field(x['state']).type==pa.uint8() and not schema.field(x['state']).nullable
  n=0
  with jpath.open() as j:
   for g in range(f.num_row_groups):
    batch=f.read_row_group(g);batch.validate(full=True);a=batch.to_pylist()
    for idx,x in enumerate(fields):
     col=f.metadata.row_group(g).column(idx);stat=col.statistics;assert stat is not None and stat.null_count==sum(r[x['name']] is None for r in a)
     vals=[r[x['name']] for r in a if r[x['name']] is not None]
     if vals and not pa.types.is_floating(schema.field(x['name']).type) and stat.has_min_max:assert (stat.min,stat.max)==(min(vals),max(vals)),(x['name'],stat.min,stat.max,min(vals),max(vals))
     if x['name'] in ('id','uint_edge') and vals:assert stat.has_min_max
     if pa.types.is_floating(schema.field(x['name']).type):assert not stat.has_min_max
    for arow in a:
     row=json.loads(next(j))
     for x in fields:
      k=x['name'];t=schema.field(k).type;state=arow[x['state']];v=arow[k]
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
  assert n=={'sqlite':16000,'pypi':21559}[name]
  print(json.dumps(dict(source=name,codec=codec,rows=n,groups=f.num_row_groups,file_bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),exact=True,stats=True,pyarrow=pa.__version__)))
f=pq.read_table(root/'control.parquet');f.validate(full=True);m=json.loads(f.schema.metadata[b'zeros3.fields']);a=f.to_pylist();assert len(a)==2 and f.schema.names[:2]==['__zs_state_1','id'] and len(set(f.schema.names))==4;assert a[0][m[0]['state']]==0 and a[1][m[0]['state']]==1;print(json.dumps(dict(control='collision',names=f.schema.names,exact=True)))
f=pq.read_table(root/'empty.parquet');assert f.schema.metadata[b'zeros3.zero_projection']==b'true' and f.to_pylist()==[{'__zs_row_present':True}]*2;print(json.dumps(dict(control='zero_projection',rows=2,exact=True)))
f=pq.read_table(root/'high.parquet');m=json.loads(f.schema.metadata[b'zeros3.fields']);assert m[1]['id']==2147483648 and f['high'][0].as_py()==b'\x00\xff' and b'PARQUET:field_id' not in (f.schema.field('high').metadata or {});print(json.dumps(dict(control='high_field_id_explicit_mapping',exact=True)))
