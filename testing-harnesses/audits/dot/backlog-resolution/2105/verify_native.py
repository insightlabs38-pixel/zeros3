import pathlib,hashlib,json,numpy as np,zarr,numcodecs
d=pathlib.Path(__file__).parent;fix=json.loads((d/'fixture.json').read_text());rows=[]
for out in sorted(d.glob('native-*')):
 if not (out/'restored').is_dir() or not (out/'frames.json').is_file():continue
 g=zarr.open_group(str(out/'restored'),mode='r',zarr_format=3)
 for name,q in fix['arrays'].items():
  a=np.ascontiguousarray(g[name][...]);h=hashlib.sha256(a.tobytes()).hexdigest();assert h==q['updated_sha256'],(out,name,h,q)
  rows.append({'run':out.name,'array':name,'sha256':h})
 for q in json.loads((out/'frames.json').read_text()):
  raw=bytes(numcodecs.Blosc().decode((out/'frames'/q['name']).read_bytes()))
  assert len(raw)==q['bytes'] and hashlib.sha256(raw).hexdigest()==q['sha256'],(out,q)
  rows.append({'run':out.name,'frame':q['name'],'sha256':q['sha256']})
assert rows
(d/'external-results.json').write_text(json.dumps(rows,indent=2)+'\n');print('independent verified native Blosc arrays/frames',len(rows))
