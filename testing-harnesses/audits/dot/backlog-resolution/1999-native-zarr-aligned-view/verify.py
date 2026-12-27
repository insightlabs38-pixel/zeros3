import pathlib,json,hashlib,zarr,numpy as np
d=pathlib.Path(__file__).parent
r=json.loads(pathlib.Path('/tmp/zs-resume/studies/1998/results.json').read_text())['results']
for i,x in enumerate(r):
 p=d/'out/extracted'/f'{i:02d}';v=np.asarray(zarr.open_array(str(p),mode='r')[:]);assert list(v.shape)==x['shape'] and hashlib.sha256(v.tobytes()).hexdigest()==x['logical_sha256']
 for o in x['entries']:assert hashlib.sha256((p/o['target']).read_bytes()).hexdigest()==o['sha256']
 print(i,x['name'],v.shape,len(x['entries']),x['missing'],flush=True)
assert len(r)==28
