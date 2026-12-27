import zarr,numpy as np,pathlib,json,hashlib
d=pathlib.Path(__file__).parent;m=json.loads((d/'manifest.json').read_text())
for i,c in enumerate(m['cases']):
 p=d/'out/extracted'/str(i);a=zarr.open_array(str(p),mode='r');assert list(a.shape)==c['shape'];assert json.loads((p/'zarr.json').read_text())==c['metadata']
 for s in c['samples']:
  x,y=s['coord'];v=np.asarray(a[x:x+8,y:y+8]);assert hashlib.sha256(v.tobytes()).hexdigest()==s['sha256']
 print(i,a.shape,len(c['files']),c['missing'],len(c['samples']))
