import pathlib,sys,json,hashlib,tiledb,numpy as np,shutil
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}));src=pathlib.Path(sys.argv[2]);shutil.copytree(src,root)
with tiledb.open(str(src),'r',timestamp=3000,ctx=ctx) as a:d=a[:]
seed=np.asarray(d['v'],dtype='<i2');v=np.resize(seed,200000).astype('<i2');receipts=[];versions=[]
for i in range(8):
 t=10000+i*1000;key='weather-map' if i<6 else 'weather-map-extended';
 if i:
  pos=[(i*9871)%len(v),(i*131071)%len(v),min(len(v)-1,i*32768-1)];v=v.copy();v[pos]=(v[pos].astype('i4')+i*17).astype('i2')
 with tiledb.open(str(root),'w',timestamp=t,ctx=ctx) as a:
  if i==6:del a.meta['weather-map']
  a.meta[key]=v;a.meta['generation']=np.int32(i)
 versions.append((t,key,v.copy()))
for t,key,v in versions:
 with tiledb.open(str(root),'r',timestamp=t,ctx=ctx) as a:
  actual=np.asarray(a.meta[key],dtype='<i2');assert np.array_equal(actual,v);assert int(a.meta['generation'])==(t-10000)//1000
 f=next(x for x in (root/'__meta').iterdir() if x.is_file() and x.name.startswith(f'__{t}_{t}_'));receipts.append(dict(timestamp=t,key=key,file=f.name,wire_bytes=f.stat().st_size,wire_sha=hashlib.sha256(f.read_bytes()).hexdigest(),value_sha=hashlib.sha256(v.tobytes()).hexdigest()))
print(json.dumps(receipts,indent=2))
