import pathlib,json,hashlib,numpy as np,zarr
p=pathlib.Path(__file__).parent;f=json.loads((p.parent/'2117'/'fixture.json').read_text())
for root in sorted(p.glob('native-*')):
 if not root.is_dir():continue
 g=zarr.open_group(str(root),mode='r',zarr_format=2)
 for name,q in f['arrays'].items():
  a=g[name];v=np.ascontiguousarray(a[...],dtype=a.dtype.newbyteorder('<'));assert list(v.shape)==q['shape'] and v.nbytes==q['bytes'] and hashlib.sha256(v.tobytes()).hexdigest()==q['sha256']
 print(root.name,'all four external HDF5 via native Zarr export exact')
