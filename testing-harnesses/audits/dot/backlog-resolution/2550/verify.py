import pathlib,json,numpy as np,hashlib
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2nd2550-npy');n=0
for r in json.loads((p/'fixtures.json').read_text()):
 for i,q in enumerate(r['queries']):
  a=np.load(d/f"{r['name']}-{i}.npy",allow_pickle=False)
  assert list(a.shape)==q['shape'] and a.dtype.str==q['dtype'] and hashlib.sha256(a.tobytes()).hexdigest()==q['canonicalSHA'],(r['name'],i,a.shape,a.dtype,q)
  n+=1
print('actual native-written NPY reopened exact',n)
