import pathlib,json,hashlib,numpy as np
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2nd-native2588')
for f in sorted(base.glob('lane-*/external.json')):
 rows=json.loads(f.read_text())
 for r in rows:
  a=np.load(r['Path'],allow_pickle=False)
  assert list(a.shape)==r['Shape'] and a.dtype==np.dtype(r['Dtype']).newbyteorder('<'),r
  assert hashlib.sha256(np.ascontiguousarray(a).tobytes()).hexdigest()==r['SHA'],r
 print(f.parent.name,len(rows),'actual independent NumPy special outputs exact')
