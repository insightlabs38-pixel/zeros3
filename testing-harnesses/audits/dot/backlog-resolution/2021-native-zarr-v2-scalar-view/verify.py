import zarr,numpy as np,pathlib,json,hashlib
d=pathlib.Path(__file__).parent;m=json.loads(pathlib.Path('/tmp/zs-resume/studies/2015/results.json').read_text())
for i,x in enumerate(m):
 a=zarr.open_array(str(d/'out/extracted'/str(i)),mode='r');v=np.asarray(a[:] if x['shape'] else a[()]);assert list(v.shape)==x['shape'] and hashlib.sha256(v.tobytes()).hexdigest()==x['logical_sha256'];print(i,x['name'],v.shape)
