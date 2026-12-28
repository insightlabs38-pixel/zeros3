import pathlib,json,hashlib,numpy as np,tensorstore as ts
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-native2583')
for f in sorted(base.glob('lane-*/external.json')):
 rows=json.loads(f.read_text())
 for r in rows:
  a=ts.open(dict(driver='n5',kvstore=dict(driver='file',path=r['Path']+'/'))).result().read().result()
  assert hashlib.sha256(np.ascontiguousarray(a).tobytes()).hexdigest()==r['SHA'],r
 print(f.parent.name,len(rows),'actual TensorStore rewritten datasets exact')
