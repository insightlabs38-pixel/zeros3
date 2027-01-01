import pathlib,json,numpy as np,netCDF4 as nc,hashlib,warnings
out=pathlib.Path(__file__).parent/'out'
files=[pathlib.Path('/tmp/zs-cdf5361/lattice.nc')]+[pathlib.Path('/tmp/zs-netcdf5292-originals')/x for x in ['scipy-scipy-example_2.nc','Unidata-netcdf-c-ref_nccopy3_subset.nc','pydata-xarray-data-air_temperature.nc']]
def sha(a):return hashlib.sha256(a).hexdigest()
def raw(a):
 a=np.asarray(a);return np.ascontiguousarray(a.astype(a.dtype.newbyteorder('>'),copy=False)).tobytes()
def tag(a):return np.asarray(a).dtype.kind+str(np.asarray(a).dtype.itemsize)
def promote(t,u):
 a,b=t[0],u[0];wa,wb=int(t[1:]),int(u[1:])
 if a!='f' and b!='f':return None
 if a=='f' and b=='f':return 'f'+str(max(wa,wb))
 if a!='f':a,b,wa,wb=b,a,wb,wa
 return 'f8'if wa==8 or wb>=4 else'f4'
def exact_int_attr(x,typ):
 if tag(x)[0] not in 'iu':return True
 return int(np.array(x,dtype=typ).item())==int(x)
def all_exact(t,u):
 if t==u:return True
 if t[0]=='f':return t=='f4' and u=='f8'
 return int(t[1:])*8<= (24 if u=='f4' else 53)
def profile(t,attrs):
 if not attrs:return t,'ok'
 if any(np.asarray(v).ndim!=0 or not np.isfinite(v) for v in attrs.values()):return None,'invalid-attribute'
 identity=attrs.get('scale_factor',1)==1 and attrs.get('add_offset',0)==0
 if identity:
  if len(attrs)==1:return t,'ok'
  target=tag(attrs['scale_factor'])
  if target[0]!='f' or not all_exact(t,target):return None,'identity-narrowing'
  return target,'ok'
 for n in ('scale_factor','add_offset'):
  if n not in attrs:continue
  val=attrs[n];u=promote(t,tag(val))
  if u is None:return None,'integer-stage'
  if not exact_int_attr(val,u):return None,'inexact-attribute'
  t=u
 return t,'ok'
records=[]
for p in files:
 with nc.Dataset(p)as d:
  for name,v in d.variables.items():
   attrs={n:v.getncattr(n)for n in ('scale_factor','add_offset')if n in v.ncattrs()}
   if not attrs:continue
   v.set_auto_maskandscale(False);x=np.asarray(v[:])
   t=tag(x);target,status=profile(t,attrs)
   r=dict(file=p.name,var=name,shape=list(x.shape),storage=t,attrs={n:tag(a)for n,a in attrs.items()},raw_sha=sha(raw(x)),status=status,target=target)
   if status=='ok':
    with warnings.catch_warnings():
     warnings.simplefilter('ignore');v.set_auto_maskandscale(True);a=np.ma.asarray(v[:])
    mask=np.ma.getmaskarray(a);valid=np.asarray(a.data)[~mask]
    actual=tag(a)
    if actual!=target and valid.size:
     raise RuntimeError((p.name,name,target,actual))
    r.update(valid=int(valid.size),mask_sha=sha(np.ascontiguousarray(mask,dtype=np.uint8).tobytes()),valid_sha=sha(raw(valid.astype(target,copy=False))),actual_dtype=actual)
   records.append(r)
(out/'profile.json').write_text(json.dumps(records,indent=2)+'\n')
from collections import Counter
print(Counter(r['status']for r in records),'admitted valid values',sum(r.get('valid',0)for r in records))
