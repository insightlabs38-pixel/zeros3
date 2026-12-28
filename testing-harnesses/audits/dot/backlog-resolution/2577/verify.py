import pathlib,json,hashlib,numpy as np,zarr
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-zarr-native2577')
for f in sorted(base.glob('lane-*/external.json')):
 n=0
 for r in json.loads(f.read_text()):
  a=zarr.open_array(r['Path'],mode='r')
  for q in r['Queries']:
   sel=tuple(slice(*map(int,x.split(':')))for x in q['Region'].split(','))
   b=np.ascontiguousarray(a[sel],dtype=np.dtype(r['Dtype']).newbyteorder('<')).tobytes()
   assert hashlib.sha256(b).hexdigest()==q['SHA'],q
   n+=1
 print(f.parent.name,n,'actual external Zarr selected outputs exact')
