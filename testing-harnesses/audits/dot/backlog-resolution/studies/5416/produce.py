import hashlib,json,pathlib,pyarrow as pa,pyarrow.parquet as pq,numpy as np
p=pathlib.Path('/tmp/zs-tlc5397');d=pathlib.Path('/tmp/zs-spill5416');d.mkdir(exist_ok=True)
out=pathlib.Path(__file__).parent/'out';sha=lambda b:hashlib.sha256(b).hexdigest()
pins=dict((n,h) for h,n in (line.split('  ') for line in (out.parent.parent/'5397/out/source.sha256').read_text().splitlines()))
manifest=[]
cols=['VendorID','lpep_pickup_datetime','lpep_dropoff_datetime','PULocationID','DOLocationID','trip_distance']
for name,h in sorted(pins.items()):
 f=p/name;assert sha(f.read_bytes())==h
 t=pq.read_table(f,columns=cols);assert all(t[x].null_count==0 for x in cols)
 v=[]
 for x in cols:
  a=t[x].combine_chunks()
  if pa.types.is_timestamp(a.type):a=a.cast(pa.int64())
  if pa.types.is_floating(a.type):
   b=np.asarray(a.to_numpy(),dtype='<f8').view('<i8')
  else:b=np.asarray(a.to_numpy(),dtype='<i8')
  v.append(b)
 v.append(np.arange(t.num_rows,dtype='<i8'))
 b=np.column_stack(v).astype('<i8').tobytes();q=d/(name+'.bin');q.write_bytes(b)
 manifest.append(dict(name=name,rows=t.num_rows,bytes=len(b),sha256=sha(b),original_sha=h))
(out/'manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
print(manifest)
