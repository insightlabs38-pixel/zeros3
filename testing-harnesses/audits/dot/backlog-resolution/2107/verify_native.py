import pathlib,blosc2,json,hashlib,numpy as np
p=pathlib.Path(__file__).parent;r=json.loads((p.parent/'2106/results.json').read_text())
for q in r['results']:
 for cut in ['false','true']:
  for i,arm in enumerate(['before','after']):
   f=p/f"native-{q['layout']}-{cut}-{i}.b2nd"
   b=f.read_bytes();assert hashlib.sha256(b).hexdigest()==q[arm]['frame_sha256']
   a=blosc2.open(str(f),mode='r')[...];assert hashlib.sha256(np.ascontiguousarray(a).tobytes()).hexdigest()==q[arm]['logical_sha256']
   print(f.name,'external identity verified',a.shape)
