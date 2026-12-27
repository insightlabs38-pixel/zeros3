import pathlib,json,hashlib,zarr,numpy as np
d=pathlib.Path(__file__).parent;p=d/'data'/'huge';shape=(1<<30,1<<30,1<<20);g=(16,16,16);x=np.asarray(zarr.open_array('/tmp/zs-resume/studies/1937/data/t5-zstd-base',mode='r')[:]).ravel();a=zarr.create_array(str(p),shape=shape,dtype='float32',chunks=g,compressors=[zarr.codecs.ZstdCodec(level=3)],fill_value=0.,overwrite=True)
positions=[(0,0,0),(shape[0]-16,shape[1]-16,shape[2]-16)];samples=[]
for j,q in enumerate(positions):
 v=x[j*4096:(j+1)*4096].reshape(g);s=tuple(slice(i,i+16)for i in q);a[s]=v;got=np.asarray(a[s]);assert got.tobytes()==v.tobytes();samples.append(dict(coord=q,sha256=hashlib.sha256(got.tobytes()).hexdigest()))
q=(32,32,32);s=tuple(slice(i,i+16)for i in q);got=np.asarray(a[s]);assert got.tobytes()==bytes(4096*4);samples.append(dict(coord=q,sha256=hashlib.sha256(got.tobytes()).hexdigest()))
total=1
for n,k in zip(shape,g):total*=n//k
files=[]
for p2 in sorted(p.rglob('*')):
 if p2.is_file():b=p2.read_bytes();files.append(dict(path=str(p2.relative_to(p)),bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
r=dict(shape=shape,grid=g,total=str(total),missing=str(total-2),present=2,source=str(p),files=files,samples=samples);(d/'manifest.json').write_text(json.dumps(r,indent=2)+'\n');print(r['total'],r['missing'],len(files),flush=True)
