import pathlib,json,hashlib,numpy as np
p=pathlib.Path(__file__).resolve().parent; w=p.parent
rows=json.loads((w/'hdfarray925-study/projection.json').read_text())
out=[]
for row in rows:
 shape=row['shape'];item=row['itemsize']; dims=len(shape);a=np.fromfile(w/'hdf925-canonical'/(row['source']+'.array'),dtype=np.uint8).reshape(tuple(shape)+(item,))
 for axis in range(dims):
  ext=[min(x, 8 if axis!=i else 1) for i,x in enumerate(shape)]
  for placement in range(3):
   starts=[0 if placement==0 else (n-e)//2 if placement==1 else n-e for n,e in zip(shape,ext)]
   slices=tuple(slice(s,s+e) for s,e in zip(starts,ext));b=a[slices].tobytes()
   out.append(dict(source=row['source'],name=f'axis-{axis}-{placement}',start=starts,extent=ext,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
 for name,ext in [('plane',[1]+[min(n,64) for n in shape[1:]]),('tile',[min(n,16) for n in shape]),('line',[1]*(dims-1)+[shape[-1]]),('wide',[min(n,32) for n in shape])]:
  for placement in range(3):
   starts=[0 if placement==0 else (n-e)//2 if placement==1 else n-e for n,e in zip(shape,ext)];b=a[tuple(slice(s,s+e) for s,e in zip(starts,ext))].tobytes()
   out.append(dict(source=row['source'],name=f'{name}-{placement}',start=starts,extent=ext,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
(p/'expected.json').write_text(json.dumps(out,indent=2)+'\n');print(len(out),'independently hashed complete rectangular queries')
