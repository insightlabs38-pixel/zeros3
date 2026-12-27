import zarr,numpy as np,pathlib,json,hashlib
d=pathlib.Path(__file__).parent;m=json.loads(pathlib.Path('/tmp/zs-resume/studies/2027/manifest.json').read_text());root=d/'out/extracted'
a=zarr.open_array(str(root/'0'),mode='r');assert list(a.shape)==m['shape']
for s in m['samples']:
 q=s['coord'];v=np.asarray(a[tuple(slice(i,i+16)for i in q)]);assert hashlib.sha256(v.tobytes()).hexdigest()==s['sha256']
for i,s in [(1,m['samples'][0]),(2,m['samples'][2])]:
 a=zarr.open_array(str(root/str(i)),mode='r');assert list(a.shape)==m['grid'];assert hashlib.sha256(np.asarray(a[:]).tobytes()).hexdigest()==s['sha256']
print('exact huge sample and both small/fill views')
