import pathlib,json,hashlib,numpy as np,tensorstore as ts
p=pathlib.Path(__file__).parent
d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-2565')
shape=(65537,32768);chunk=(128,32768)
spec=dict(driver='n5',kvstore=dict(driver='file',path=str(d)+'/'))
a=ts.open(dict(**spec,metadata=dict(dimensions=list(shape),blockSize=list(chunk),dataType='uint8',compression=dict(type='zstd',level=3)),create=True,delete_existing=True)).result()
points={(0,17):13,(65536,32767):29}
for ix,v in points.items():a[ix].write(np.uint8(v)).result()
r=ts.open(spec).result()
for ix,v in points.items():assert r[ix].read().result()==v
assert r[32768,17].read().result()==0
h=hashlib.sha256();z=bytearray(4<<20)
for start in range(0,shape[0],chunk[0]):
 n=min(chunk[0],shape[0]-start)*shape[1]
 for (i,j),v in points.items():
  if start<=i<start+chunk[0]:z[(i-start)*shape[1]+j]=v
 h.update(memoryview(z)[:n])
 for (i,j),v in points.items():
  if start<=i<start+chunk[0]:z[(i-start)*shape[1]+j]=0
files={}
for f in sorted(d.rglob('*')):
 if f.is_file():
  b=f.read_bytes();files[f.relative_to(d).as_posix()]=dict(sha=hashlib.sha256(b).hexdigest(),bytes=len(b))
receipt=dict(path=str(d),shape=list(shape),chunk=list(chunk),files=files,logical=shape[0]*shape[1],logicalSHA=h.hexdigest(),points=[list(k)+[v]for k,v in points.items()])
(p/'fixtures.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(receipt)
