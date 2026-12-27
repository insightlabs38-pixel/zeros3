import zarr,pathlib,numpy as np,json,hashlib
d=pathlib.Path(__file__).parent;count=0
for group in [2003,2010]:
 a=json.loads((pathlib.Path('/tmp/zs-resume/studies')/str(group)/'results.json').read_text())['results']
 for i,x in enumerate(a):
  p=d/'out/extracted'/f'{group}-{i:02d}';v=np.asarray(zarr.open_array(str(p),mode='r')[:]);assert list(v.shape)==x['shape'] and hashlib.sha256(v.tobytes()).hexdigest()==x['logical_sha256'];count+=1;print(group,i,x['name'],v.shape)
assert count==26
