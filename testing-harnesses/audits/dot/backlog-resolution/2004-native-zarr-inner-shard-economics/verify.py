import zarr,pathlib,numpy as np,json,hashlib
d=pathlib.Path(__file__).parent;a=json.loads(pathlib.Path('/tmp/zs-resume/studies/2003/results.json').read_text())['results']
for i,x in enumerate(a):
 p=d/'out/extracted'/f'{i:02d}';v=np.asarray(zarr.open_array(str(p),mode='r')[:]);assert list(v.shape)==x['shape'] and hashlib.sha256(v.tobytes()).hexdigest()==x['logical_sha256'];print(i,x['name'],v.shape)
assert len(a)==14
