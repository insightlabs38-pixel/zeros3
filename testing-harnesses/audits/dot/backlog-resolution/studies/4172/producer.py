import pathlib,sys,json,hashlib,pyarrow as pa,pyarrow.csv as pc
source=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
pins={'seattle-weather.csv':'0845078a290b48e3149ab8639966824110a251db4e06fc144c06ebb534af23be','cars.json':'f686a53678b21f4231e2f6a5ba7ce5761d9d39204fccdea1caa29fb8c460e319','airports.csv':'caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'}
for name,h in pins.items():
 p=source/name
 assert hashlib.sha256(p.read_bytes()).hexdigest()==h
 t=pa.Table.from_pylist(json.loads(p.read_text())) if name.endswith('.json') else pc.read_csv(p)
 cols=t.column_names
 for codec in [None,'zstd','lz4']:
  d=out/(p.stem+'-'+(codec or 'raw'));d.mkdir()
  src=[]
  projections=[cols,cols[::-1],cols[::2],cols[1::2]]
  for k,c in enumerate(projections):
   a=t.select(c);fn=f'view{k}.arrows';w=d/fn
   with pa.OSFile(str(w),'wb') as sink:
    with pa.ipc.new_stream(sink,a.schema,options=pa.ipc.IpcWriteOptions(compression=codec)) as writer:
     for b in a.to_batches(max_chunksize=256):writer.write_batch(b)
   assert pa.ipc.open_stream(str(w)).read_all().equals(a)
   src.append(dict(file=fn,rows=a.num_rows,columns=c,sha=hashlib.sha256(w.read_bytes()).hexdigest()))
  (d/'manifest.json').write_text(json.dumps(dict(sources=src,original=name,original_sha=h,codec=codec),indent=2))
