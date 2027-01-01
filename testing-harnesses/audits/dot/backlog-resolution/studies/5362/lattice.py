import hashlib, itertools, json, math, pathlib, struct, warnings
import numpy as np, netCDF4 as nc
out=pathlib.Path(__file__).parent/'out'
p=pathlib.Path('/tmp/zs-cdf5361/lattice.nc')
kinds=['i1','i2','i4','i8','u1','u2','u4','u8','f4','f8']
# The arithmetic model never delegates promotion to NumPy.
def promote(a,b):
 if a==b:return a
 ka,wa=a[0],int(a[1:]);kb,wb=b[0],int(b[1:])
 if ka=='f' or kb=='f':
  if ka==kb:return 'f'+str(max(wa,wb))
  if ka!='f':ka,kb,wa,wb=kb,ka,wb,wa
  return 'f8' if wa==8 or wb>=4 else 'f4'
 if ka==kb:return ka+str(max(wa,wb))
 if ka=='u':ka,kb,wa,wb=kb,ka,wb,wa
 if wa>wb:return 'i'+str(wa)
 return 'f8' if wb==8 else 'i'+str(wb*2)
def cast(v,k):
 if k=='f8':return float(v)
 if k=='f4':
  try:return struct.unpack('>f',struct.pack('>f',float(v)))[0]
  except OverflowError:return math.copysign(math.inf,v)
 bits=int(k[1:])*8
 w=int(v)%(1<<bits)
 return w-(1<<bits) if k[0]=='i' and w>=1<<(bits-1) else w
def encode(v,k):
 if k=='f4':return struct.pack('>f',v)
 if k=='f8':return struct.pack('>d',v)
 return int(v).to_bytes(int(k[1:]),'big',signed=k[0]=='i')
def tag(a):
 d=np.asarray(a).dtype;return d.kind+str(d.itemsize)
def model(raw,k,attrs):
 v=raw;overflow=0;steps=[]
 # netCDF4 avoids all arithmetic if both declared attrs are identity or absent.
 # Test this separately rather than silently treating dtype promotion as an identity.
 if attrs.get('scale_factor',1)==1 and attrs.get('add_offset',0)==0:
  if 'scale_factor' in attrs and 'add_offset' in attrs:
   target=tag(attrs['scale_factor'])
   if k[0]=='f' and target[0]!='f':
    bits=int(target[1:])*8
    lo=-(1<<(bits-1)) if target[0]=='i' else 0
    hi=(1<<(bits-1))-1 if target[0]=='i' else (1<<bits)-1
    if not math.isfinite(v) or int(v)<lo or int(v)>hi:return None,target,0,['unsupported-out-of-range-float-integer-cast']
   return cast(v,target),target,0,['identity-cast:'+target]
  if 'scale_factor' in attrs:
   return v,k,0,['identity-scale-only']
  if 'add_offset' in attrs:
   return v,k,0,['identity-offset-only']
  return v,k,overflow,steps
 for n in ('scale_factor','add_offset'):
  if n not in attrs:continue
  x=attrs[n];new=promote(k,tag(x))
  a=cast(v,new);b=cast(x,new)
  exact=a*b if n=='scale_factor' else a+b
  v=cast(exact,new)
  if new[0]!='f' and v!=exact:overflow+=1
  steps.append(new);k=new
 return v,k,overflow,steps
def sha(a):return hashlib.sha256(a).hexdigest()
def values(k):
 if k[0]=='f':return [-1e10,-100,-1,-0.,0.,.125,1,3.25,100,1e10]
 lim=np.iinfo(k)
 return [lim.min,lim.min+1,0,1,2,lim.max//2,lim.max-3,lim.max-2,lim.max-1,lim.max]
with nc.Dataset(p,'w',format='NETCDF3_64BIT_DATA') as d:
 d.createDimension('n',10)
 for k,sk,ok in itertools.product(kinds,kinds+[None],kinds+[None]):
  if not sk and not ok:continue
  v=d.createVariable(f'{k}_{sk}_{ok}',k,('n',));v.set_auto_maskandscale(False)
  v[:]=np.array(values(k),dtype=k)
  if sk:v.scale_factor=np.array(.125 if sk[0]=='f' else 2,dtype=sk)[()]
  if ok:v.add_offset=np.array(273.15 if ok[0]=='f' else 20,dtype=ok)[()]
 for k,sk in itertools.product(kinds,kinds):
  v=d.createVariable(f'{k}_{sk}_identity',k,('n',));v.set_auto_maskandscale(False);v[:]=np.array(values(k),dtype=k)
  v.scale_factor=np.array(1,dtype=sk)[()];v.add_offset=np.array(0,dtype=sk)[()]
 for k,sk,ok in itertools.product(kinds,kinds+[None],kinds+[None]):
  if (not sk and not ok) or sk==ok:continue
  v=d.createVariable(f'{k}_{sk}_{ok}_identity',k,('n',));v.set_auto_maskandscale(False);v[:]=np.array(values(k),dtype=k)
  if sk:v.scale_factor=np.array(1,dtype=sk)[()]
  if ok:v.add_offset=np.array(0,dtype=ok)[()]
results=[]
for f in [p,pathlib.Path('/tmp/zs-netcdf5292-originals/scipy-scipy-example_2.nc'),pathlib.Path('/tmp/zs-netcdf5292-originals/Unidata-netcdf-c-ref_nccopy3_subset.nc'),pathlib.Path('/tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc')]:
 with nc.Dataset(f) as d:
  for name,v in d.variables.items():
   attrs={n:v.getncattr(n)for n in ('scale_factor','add_offset')if n in v.ncattrs()}
   if not attrs:continue
   v.set_auto_maskandscale(False);raw=np.asarray(v[...])
   with warnings.catch_warnings():
    warnings.simplefilter('ignore');v.set_auto_maskandscale(True);actual=np.ma.asarray(v[...])
   mask=np.ma.getmaskarray(actual).reshape(-1);a=np.asarray(actual.data).reshape(-1)
   expected=bytearray();observed=bytearray();over=0;different=0;refused=0;k=tag(raw);target=tag(actual);steps=[];examples=[]
   for i,rv in enumerate(raw.reshape(-1)):
    if mask[i]:continue
    value,typ,ov,opsteps=model(rv.item(),k,attrs)
    steps=opsteps;over+=ov
    if value is None:refused+=1;continue
    e=encode(value,typ);o=encode(a[i].item(),target)
    expected+=e;observed+=o
    if typ!=target or e!=o:
     different+=1
     if len(examples)<3:examples.append((repr(rv.item()),repr(value),repr(a[i].item()),typ,target))
   results.append(dict(file=f.name,var=name,raw=k,attrs={n:tag(x) for n,x in attrs.items()},valid=int((~mask).sum()),steps=steps,actual=target,mismatches=different,refused=refused,overflows=over,expected_sha=sha(expected),actual_sha=sha(observed),examples=examples))
(out/'lattice.json').write_text(json.dumps(results,indent=2)+'\n')
(out/'producer.json').write_text(json.dumps(dict(name=p.name,bytes=p.stat().st_size,sha256=sha(p.read_bytes()),numpy=np.__version__,netCDF4=nc.__version__),indent=2)+'\n')
bad=[r for r in results if r['mismatches']]
print('cases',len(results),'exact',len(results)-len(bad),'mismatches',len(bad),'integer overflow cases',sum(bool(r['overflows'])for r in results),'refused cases',sum(bool(r['refused'])for r in results),'refused values',sum(r['refused']for r in results),'values',sum(r['valid']for r in results))
for r in bad[:45]:print(r['var'],r['raw'],r['attrs'],r['steps'],r['actual'],r['mismatches'],r['examples'])
