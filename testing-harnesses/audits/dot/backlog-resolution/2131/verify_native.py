import pathlib,json,hashlib,numpy as np,zarr,sys
p=pathlib.Path(__file__).parent;root=pathlib.Path(sys.argv[1]);fine=json.loads((p.parent/'2129'/'results.json').read_text());mixed=json.loads((p.parent/'2117'/'fixture.json').read_text())
g=zarr.open_group(str(root/'fine-4096'),mode='r',zarr_format=2);a=g['air'];v=np.ascontiguousarray(a[...],dtype=a.dtype.newbyteorder('<'));assert list(v.shape)==fine['shape'] and hashlib.sha256(v.tobytes()).hexdigest()==fine['logical_sha256'];print('native 20075-range fine export independently decoded',v.nbytes,flush=True)
g=zarr.open_group(str(root/'mixed'),mode='r',zarr_format=2)
for name,q in mixed['arrays'].items():
 a=g[name];v=np.ascontiguousarray(a[...],dtype=a.dtype.newbyteorder('<'));assert list(v.shape)==q['shape'] and v.nbytes==q['bytes'] and hashlib.sha256(v.tobytes()).hexdigest()==q['sha256']
 print('mixed native export exact',name,flush=True)
