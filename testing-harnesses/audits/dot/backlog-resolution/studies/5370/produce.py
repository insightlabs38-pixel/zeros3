import pathlib,json,hashlib,numpy as np,netCDF4 as nc
out=pathlib.Path(__file__).parent/'out'
root=pathlib.Path('/tmp/zs-cdf5370');root.mkdir(exist_ok=True)
path=root/'sorted.nc';rng=np.random.default_rng(5370);n=1024
kinds=['i1','i2','i4','i8','u1','u2','u4','u8','f4','f8']
with nc.Dataset(path,'w',format='NETCDF3_64BIT_DATA')as d:
 d.createDimension('n',n);d.createDimension('m',2);d.createDimension('empty',None)
 for k in kinds:
  v=d.createVariable(k,k,('n',));v.set_auto_maskandscale(False);dt=np.dtype(k)
  if dt.kind in 'iu':
   x=np.frombuffer(rng.bytes(n*dt.itemsize),dt).copy()
   lim=np.iinfo(dt);x[:8]=[lim.min,lim.max,lim.min,0,0,1,lim.max-1,lim.max]
  else:
   x=rng.standard_normal(n).astype(dt);lim=np.finfo(dt)
   x[:8]=[-lim.max,lim.max,-0.,0.,0.,-1.,1.,lim.max]
  v[:]=np.sort(x,kind='stable')
 for name,x,k,dims in [('unsorted',np.arange(n,dtype='i4')[::-1],'i4',('n',)),('nan',np.r_[np.arange(n-1,dtype='f4'),np.nan],'f4',('n',)),('inf',np.r_[np.arange(n-1,dtype='f8'),np.inf],'f8',('n',)),('matrix',np.zeros((n,2),dtype='i4'),'i4',('n','m')),('char',np.full(n,b'x',dtype='S1'),'S1',('n',)),('empty_axis',np.empty(0,dtype='i4'),'i4',('empty',))]:
  v=d.createVariable(name,k,dims);v.set_auto_maskandscale(False);v[:]=x
def raw(x):return np.ascontiguousarray(x.astype(x.dtype.newbyteorder('>'),copy=False)).tobytes()
def sha(b):return hashlib.sha256(b).hexdigest()
cases=[]
for f in [path,pathlib.Path('/tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc')]:
 with nc.Dataset(f) as d:
  for name,v in d.variables.items():
   if f!=path and name!='time':continue
   v.set_auto_maskandscale(False);x=np.asarray(v[:]);status='ok'if name in kinds+['time','empty_axis']else 'refused';q=[]
   if status=='ok':
    if not len(x):bounded=[(np.array(0,dtype=x.dtype),np.array(1,dtype=x.dtype))]
    else:
     bounded=[(x[0],x[-1]),(x[0],x[0]),(x[-1],x[-1])]
     for _ in range(100):
      a,b=sorted(rng.integers(0,len(x),2));bounded.append((x[a],x[b]))
    for a,b in bounded:
     q.append(dict(lo=raw(np.asarray(a)).hex(),hi=raw(np.asarray(b)).hex(),start=int(np.searchsorted(x,a,'left')),end=int(np.searchsorted(x,b,'left'))))
   cases.append(dict(file=f.name,var=name,typ=x.dtype.str,shape=list(x.shape),status=status,sha256=sha(raw(x)),queries=q))
(out/'oracle.json').write_text(json.dumps(cases,indent=2)+'\n')
(out/'producer.json').write_text(json.dumps(dict(file=path.name,bytes=path.stat().st_size,sha256=sha(path.read_bytes())),indent=2)+'\n')
print('profiles',len(cases),'accepted',sum(x['status']=='ok'for x in cases),'intervals',sum(len(x['queries'])for x in cases))
