import pathlib,json,hashlib,shutil,numpy as np,tensorstore as ts
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-2582');d.mkdir(exist_ok=True)
sha=lambda x:hashlib.sha256(x).hexdigest()
rows=json.loads((p.parent/'2564/fixtures.json').read_text())+json.loads((p.parent/'2580/fixtures.json').read_text())
out=[]
for f in rows:
 name=f['name'];path=d/(name+'-external');shutil.copytree(f['path'],path,dirs_exist_ok=True)
 spec=dict(driver='n5',kvstore=dict(driver='file',path=str(path)+'/'));a=ts.open(spec).result();orig=a.read().result();dtype=orig.dtype
 assert sha(np.ascontiguousarray(orig).tobytes())==f['queries'][0]['sha']
 want=orig.copy();edits=[]
 selections=[tuple(slice(1,n,3)for n in orig.shape),tuple(slice(max(0,n-2),n)for n in orig.shape)]
 for i,sel in enumerate(selections):
  v=np.ascontiguousarray(want[sel])
  if dtype.kind in 'iu':data=np.bitwise_xor(v,np.array(1,dtype=dtype))
  else:data=(v+np.array(1.25,dtype=dtype)).astype(dtype)
  data=np.ascontiguousarray(data);raw=d/(name+f'-{i}.bin');raw.write_bytes(data.tobytes())
  a[sel].write(data).result();want[sel]=data
  rr=ts.open(spec).result();actual=rr.read().result();assert np.array_equal(actual,want,equal_nan=True)
  edits.append(dict(region=','.join(f'{s.start}:{s.stop}:{s.step or 1}'for s in sel),path=str(raw),sha=sha(raw.read_bytes()),logicalSHA=sha(np.ascontiguousarray(actual).tobytes()),shape=list(data.shape)))
 out.append(dict(name=name,path=f['path'],files=f['files'],shape=f['shape'],dtype=f['dtype'],originalSHA=f['queries'][0]['sha'],edits=edits));print(name,'actual stepped/edge',len(edits),[e['shape']for e in edits])
(p/'fixtures.json').write_text(json.dumps(out,indent=1)+'\n')
print('actual source stages',len(out),'independent edits',sum(len(r['edits'])for r in out))
