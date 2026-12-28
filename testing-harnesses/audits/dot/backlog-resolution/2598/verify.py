import pathlib,json,hashlib,pyarrow as pa
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-batch-arrow-native2598')
for f in sorted(base.glob('lane-*/external.json')):
 rows=json.loads(f.read_text())
 for r in rows:
  data=pathlib.Path(r['Path']).read_bytes()
  assert len(data)==r['Bytes'] and hashlib.sha256(data).hexdigest()==r['SHA']
  a=pa.ipc.open_stream(pa.py_buffer(data)).read_all();assert a.num_rows==r['Rows']
  print(pathlib.Path(r['Path']).name,len(data),a.num_rows,'actual PyArrow IPC stream exact')
 print('native lane',f.parent.name,len(rows),'independent streams')
