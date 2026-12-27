import pathlib,json,hashlib
import zarr,numpy as np
d=pathlib.Path(__file__).parent;p=d/'data'/'huge';shape=(1<<34,1<<20);g=(256,16);x=np.asarray(zarr.open_array('/tmp/zs-resume/studies/1937/data/t5-zstd-base',mode='r')[:]).ravel();a=zarr.create_array(str(p),shape=shape,dtype='float32',chunks=g,compressors=[zarr.codecs.ZstdCodec(level=3)],fill_value=0.,overwrite=True)
positions=[(0,0),(1<<30,16),(shape[0]-256,shape[1]-16),(shape[0]-512,shape[1]-32)]
for j,(i,k) in enumerate(positions):
 v=x[j*4096:(j+1)*4096].reshape(g);a[i:i+256,k:k+16]=v
 assert np.asarray(a[i:i+256,k:k+16]).tobytes()==v.tobytes()
assert np.asarray(a[512:520,512:520]).tobytes()==bytes(8*8*4)
cases=[]
for lo,hi in [([0,0],list(shape)),([shape[0]-1024,shape[1]-64],list(shape)),([1<<30,0],[(1<<30)+1024,64]),([512,512],[1024,1024])]:
 m=json.loads((p/'zarr.json').read_text());targetShape=[v-u for u,v in zip(lo,hi)];m['shape']=targetShape;grid=[(v-u)//k for u,v,k in zip(lo,hi,g)];files=[]
 for f in sorted(p.rglob('*')):
  if not f.is_file()or f.name=='zarr.json':continue
  ix=[int(z)for z in f.relative_to(p).parts[1:]];coord=[i*k for i,k in zip(ix,g)]
  if all(u<=x<v for u,x,v in zip(lo,coord,hi)):
   target='/'.join(['c',*[str(i-u//k)for i,u,k in zip(ix,lo,g)]]);b=f.read_bytes();files.append(dict(source=str(f.relative_to(p)),target=target,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
 samples=[]
 for pos in positions+[(512,512)]:
  if all(u<=x<v for u,x,v in zip(lo,pos,hi)):
   srcval=np.asarray(a[pos[0]:pos[0]+8,pos[1]:pos[1]+8]);samples.append(dict(coord=[x-u for x,u in zip(pos,lo)],sha256=hashlib.sha256(srcval.tobytes()).hexdigest()))
 cases.append(dict(lo=lo,hi=hi,shape=targetShape,present=len(files),missing=grid[0]*grid[1]-len(files),selected=sum(x['bytes']for x in files),files=files,metadata=m,samples=samples));print(cases[-1]['shape'],cases[-1]['present'],cases[-1]['missing'])
(d/'manifest.json').write_text(json.dumps(dict(source=str(p),cases=cases),indent=2)+'\n')
