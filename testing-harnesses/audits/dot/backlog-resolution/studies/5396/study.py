import bisect,glob,hashlib,json,math,os,pathlib,random
import netCDF4,numpy as np
P=pathlib.Path(__file__).resolve().parents[2]
root=pathlib.Path('/tmp/zs-netcdf5292-originals')
weather=root/'pydata-xarray-data-air_temperature.nc'
with netCDF4.Dataset(weather) as d:actual=np.asarray(d.variables['time'][:],dtype=np.float64)
assert len(actual)==2920
derived=pathlib.Path('/tmp/zs-cdf5396');derived.mkdir(exist_ok=True);path=derived/'weather-rounded.nc'
with netCDF4.Dataset(path,'w',format='NETCDF3_64BIT_DATA') as d:
 d.createDimension('time',len(actual))
 raw=np.rint(actual-actual[0]);assert raw.min()>=-32766 and raw.max()<=32767;raw=raw.astype(np.int16)
 for name,scale,offset,mask in [
  ('rounded_positive',np.float32(.125),np.float32(1e8),[]),
  ('rounded_negative',np.float32(-.125),np.float32(1e8),[]),
  ('rounded_very_coarse',np.float32(.125),np.float32(1e10),[]),
  ('rounded_masked',np.float32(.125),np.float32(1e8),list(range(0,len(actual),19))),
  ('negative_dense_mask',np.float32(-.125),np.float32(1e8),list(range(0,len(actual),2))),
  ('all_masked',np.float32(.125),np.float32(1e8),list(range(len(actual))))]:
  a=raw.copy();a[mask]=-32767
  v=d.createVariable(name,'i2',('time',),fill_value=np.int16(-32767));v.set_auto_maskandscale(False);v[:]=a;v.scale_factor=scale;v.add_offset=offset
def scalar(a):return a.item() if hasattr(a,'item') else a
def intervals(indices):
 out=[]
 for i in indices:
  if out and out[-1][1]==i:out[-1][1]+=1
  else:out.append([i,i+1])
 return out
results=[];source_files=[]
rng=random.Random(5395)
for file in [path]:
 source_files.append(dict(name=file.name,sha256=hashlib.sha256(file.read_bytes()).hexdigest(),size=file.stat().st_size))
 with netCDF4.Dataset(file) as d:
  for name,v in d.variables.items():
   if v.ndim!=1 or v.dtype.kind not in 'iuf' or not v.shape[0]:continue
   if file!=path and name not in ('time','lat','lon','latitude','longitude','month','level') and not set(v.ncattrs())&{'scale_factor','add_offset'}:continue
   a=np.ma.asarray(v[:]);mask=np.ma.getmaskarray(a);data=np.asarray(a.data);idx=np.flatnonzero(~mask).tolist();valid=[scalar(data[i]) for i in idx]
   if any(isinstance(x,float) and not math.isfinite(x) for x in valid):
    results.append(dict(file=file.name,var=name,status='nonfinite',n=len(data)));continue
   asc=all(x<=y for x,y in zip(valid,valid[1:]));desc=all(x>=y for x,y in zip(valid,valid[1:]))
   if not asc and not desc:
    results.append(dict(file=file.name,var=name,status='nonmonotonic',n=len(data)));continue
   runs=intervals(idx);ends=[];n=0
   for a0,b0 in runs:n+=b0-a0;ends.append(n)
   bits=np.packbits(~mask,bitorder='little');words=[];prefix=[];total=0
   for i in range(0,len(bits),8):
    w=int.from_bytes(bits[i:i+8].tobytes(),'little');words.append(w);total+=w.bit_count();prefix.append(total)
   assert total==n
   def bitposition(rank):
    w=bisect.bisect_right(prefix,rank);below=prefix[w-1] if w else 0
    q=words[w]
    for _ in range(rank-below):q&=q-1
    return w*64+(q&-q).bit_length()-1
   def position(rank):
    if not asc:rank=n-1-rank
    j=bisect.bisect_right(ends,rank);base=ends[j-1] if j else 0
    pos=runs[j][0]+rank-base
    assert pos==bitposition(rank)
    return pos
   reads=0
   def get(rank):
    nonlocal_dummy=0
    p=position(rank);q=v[p]
    assert not np.ma.is_masked(q);return scalar(q)
   def lower(x):
    l=0;h=n;reads=0
    while l<h:
     m=(l+h)//2;reads+=1
     if get(m)<x:l=m+1
     else:h=m
    return l,reads
   if valid:assert data.dtype==np.float32 and len(set(valid))<len(valid), (name,data.dtype,len(set(valid)),len(valid))
   assert [position(k) for k in range(n)]==(idx if asc else idx[::-1])
   queries=[(-math.inf,math.inf),(0,0)]
   if valid:
    test_values=sorted(set(valid));sample=[test_values[i] for i in sorted(set([0,len(test_values)-1]+[rng.randrange(len(test_values)) for _ in range(min(40,len(test_values)))]))]
    for q in sample:
     if isinstance(q,int):prev=q-1;nxt=q+1
     else:prev=math.nextafter(q,-math.inf);nxt=math.nextafter(q,math.inf)
     queries.extend([(q,nxt),(prev,q),(q,q)])
    queries.extend([(sample[i],sample[-1-i]) if sample[i]<=sample[-1-i] else (sample[-1-i],sample[i]) for i in range(len(sample))])
   h=hashlib.sha256();returned=0
   for low,high in queries:
    lo,r0=lower(low);hi,r1=lower(high);reads+=r0+r1
    got=sorted(position(k) for k in range(lo,hi))
    expect=[i for i in idx if low<=scalar(data[i])<high]
    assert got==expect,(file.name,name,low,high,got[:3],expect[:3])
    h.update(json.dumps(intervals(got),separators=(',',':')).encode()+b'\n');returned+=len(got)
   results.append(dict(file=file.name,var=name,status='ok',n=len(data),valid=n,asc=asc,desc=desc,physical_dtype=str(data.dtype),raw_dtype=str(v.dtype),distinct=len(set(valid)),mask_runs=len(runs),run_bytes=16*len(runs),bitmap_bytes=(len(data)+7)//8,bitmap_rank_bytes=len(bits)+4*len(prefix),query_count=len(queries),returned=returned,point_reads=reads,logical_read=reads*v.dtype.itemsize,full_scan_bytes=len(queries)*len(data)*v.dtype.itemsize,sha256=h.hexdigest()))
out=dict(netcdf4=netCDF4.__version__,numpy=np.__version__,sources=source_files,results=results)
(P/'studies/5396/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
ok=[r for r in results if r['status']=='ok'];print('profiles',len(results),'admitted',len(ok),'queries',sum(r['query_count'] for r in ok),'refused',len(results)-len(ok))
for r in ok:
 if r['file']==path.name:print(r['var'],r['valid'],r['distinct'],r['mask_runs'],r['logical_read'],r['full_scan_bytes'])
