import pathlib,hashlib,json,re,numpy as np,zarr,numcodecs
p=pathlib.Path(__file__).parent;fix=json.loads((p.parent/'2105/fixture.json').read_text());rows=[]
for lane in ('panel','race'):
 for x in re.findall(r'external fixture (/tmp/zs-resume/studies/2105/native-\d+) and (\d+) frames',(p/'out'/f'{lane}.txt').read_text()):
  out=pathlib.Path(x[0]);g=zarr.open_group(str(out/'restored'),mode='r',zarr_format=3)
  for name,q in fix['arrays'].items():
   h=hashlib.sha256(np.ascontiguousarray(g[name][...]).tobytes()).hexdigest();assert h==q['updated_sha256'];rows.append((lane,name,h))
  frames=json.loads((out/'frames.json').read_text());assert len(frames)==int(x[1])
  for q in frames:
   b=bytes(numcodecs.Blosc().decode((out/'frames'/q['name']).read_bytes()));h=hashlib.sha256(b).hexdigest();assert len(b)==q['bytes'] and h==q['sha256'];rows.append((lane,q['name'],h))
assert len(rows)==280,len(rows)
(p/'prior-external-results.json').write_text(json.dumps(rows,indent=2)+'\n')
print('exact prior native written arrays/frames independently verified',len(rows))
