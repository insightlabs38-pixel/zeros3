import pathlib,sys,json,hashlib,tiledb,numpy as np,shutil
root=pathlib.Path(sys.argv[1]);src=pathlib.Path(sys.argv[2]);shutil.copytree(src,root);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}));
with tiledb.open(str(root),'r',timestamp=10000,ctx=ctx) as a:v=np.asarray(a.meta['large-dithered-weather'],dtype='<i2').copy()
old=hashlib.sha256(v.tobytes()).hexdigest();v2=v.copy();indices=[32764,1000001,3900000];v2[indices]=(v2[indices].astype('i4')+173).astype('i2')
with tiledb.open(str(root),'w',timestamp=11000,ctx=ctx) as a:a.meta['large-dithered-weather']=v2
for t,x in [(10000,v),(11000,v2)]:
 with tiledb.open(str(root),'r',timestamp=t,ctx=ctx) as a:assert np.array_equal(np.asarray(a.meta['large-dithered-weather'],dtype='<i2'),x)
rows=[]
for t,x in [(10000,v),(11000,v2)]:
 p=next(p for p in (root/'__meta').glob(f'__{t}_{t}_*') if p.is_file());rows.append(dict(timestamp=t,file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),value_sha=hashlib.sha256(x.tobytes()).hexdigest()))
print(json.dumps(rows,indent=2))
