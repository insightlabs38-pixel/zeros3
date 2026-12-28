import pathlib,json,hashlib,numpy as np,blosc2
p=pathlib.Path(__file__).parent;sha=lambda b:hashlib.sha256(b).hexdigest()
out=[]
def queries(path,regions):
 a=blosc2.open(str(path),mode='r');results=[]
 for box in regions:
  if not box:
   s=tuple(slice(0,n) for n in a.shape)
  else:
   s=tuple(slice(*map(int,r.split(':'))) for r in box.split(','))
  q=a[s] if a.shape else a[...];q=np.ascontiguousarray(q)
  norm=q.byteswap().view(q.dtype.newbyteorder('<')) if q.dtype.byteorder=='>' else q
  results.append(dict(region=box,canonicalSHA=sha(norm.tobytes()),shape=[len(range(*z.indices(n))) for z,n in zip(s,a.shape)],dtype=norm.dtype.str))
 return list(a.shape),str(a.dtype),results
# All independently tested stepped and canonical dtype cases.
for r in json.loads((p.parent/'2550/fixtures.json').read_text()):
 path=pathlib.Path(r['path']);assert sha(path.read_bytes())==r['sha']
 shape,dtype,qq=queries(path,[q['region'] for q in r['queries']])
 out.append(dict(name=r['name'],stage=0,mode='contig',path=str(path),files={'frame':dict(sha=r['sha'],bytes=path.stat().st_size)},shape=shape,dtype=dtype,queries=qq))
# Actual multiple and large opaque metadata: include the 2MiB source header.
for r in json.loads((p.parent/'2549/fixtures.json').read_text()):
 if r['name'] not in ('large-opaque','multi','large-header'):continue
 path=pathlib.Path(r['path']);assert sha(path.read_bytes())==r['sha']
 x=blosc2.open(str(path),mode='r');shape,dtype,qq=queries(path,['',','.join(f'{n//2}:{n//2+1}:1'for n in x.shape)])
 out.append(dict(name=r['name'],stage=0,mode='contig',path=str(path),files={'frame':dict(sha=r['sha'],bytes=path.stat().st_size)},shape=shape,dtype=dtype,queries=qq))
# Exact native sparse/contig retained generations with user-visible selection.
for r in json.loads((p.parent/'2548/fixtures.json').read_text()):
 path=pathlib.Path(r['path'])
 box=[','.join(f'{lo}:{hi}:1'for lo,hi in q['slices'])for q in r['queries']]
 shape,dtype,qq=queries(path,box)
 out.append(dict(name='lifecycle-'+r['name'],stage=r['stage'],mode=r['mode'],path=str(path),files=r['files'],shape=shape,dtype=dtype,queries=qq))
(p/'fixtures.json').write_text(json.dumps(out,indent=1)+'\n')
print('actual native feature stages',len(out),'queries',sum(len(r['queries'])for r in out))
