import pathlib,json,hashlib,warnings,netCDF4 as nc,numpy as np
out=pathlib.Path(__file__).parent/'out'
attrnames={'scale_factor','add_offset','_FillValue','missing_value','valid_range','valid_min','valid_max','_Unsigned'}
def binary(a):
 a=np.asarray(a);t=a.dtype.newbyteorder('>');return np.ascontiguousarray(a.astype(t,copy=False)).tobytes().hex()
def classify(raw,attrs,compat):
 dtype=raw.dtype;unsigned=attrs.get('_Unsigned','false')
 if not isinstance(unsigned,(str,bytes)) or unsigned not in ('true','false','True','False',b'true',b'false'):return 'unsigned-attribute',None,None
 use_unsigned=unsigned in ('true','True',b'true') and dtype.kind=='i'
 if unsigned in ('true','True',b'true') and dtype.kind not in 'iu':return 'unsigned-nonnumeric-integer',None,None
 domain=raw.view(dtype.newbyteorder('=').str.replace('i','u',1)) if use_unsigned else raw
 # Preserve byte order in the signed-to-unsigned view; raw arrays from netCDF4 are native endian in these fixtures.
 if use_unsigned:domain=raw.view(np.dtype(dtype.str.replace('i','u',1)))
 def attr(name):
  a=np.asarray(attrs[name]);same=a.dtype.kind==dtype.kind and a.dtype.itemsize==dtype.itemsize
  if not same:
   if not compat:return None,'attribute-type:'+name
   if a.dtype.kind not in 'iuf' or dtype.kind not in 'iuf':return None,'attribute-type:'+name
   if dtype.kind in 'iu':
    info=np.iinfo(dtype)
    if np.any(~np.isfinite(a)) or np.any(a<info.min) or np.any(a>info.max) or np.any(a!=np.trunc(a)):return None,'attribute-unrepresentable:'+name
   with warnings.catch_warnings():
    warnings.simplefilter('ignore');z=a.astype(dtype)
   if not np.all((z==a)|(np.isnan(z)&np.isnan(a))):return None,'attribute-inexact:'+name
   a=z
  else:a=a.astype(dtype)
  return (a.view(np.dtype(dtype.str.replace('i','u',1))) if use_unsigned else a),None
 mask=np.zeros(raw.shape,bool)
 def match(v):return np.isnan(domain) if np.issubdtype(domain.dtype,np.floating) and np.isnan(v) else domain==v
 for name in ('_FillValue','missing_value'):
  if name in attrs:
   a,e=attr(name)
   if e:return e,None,None
   if name=='_FillValue' and a.size!=1:return 'fill-cardinality',None,None
   if a.size==0:return 'missing-cardinality',None,None
   for v in a.ravel():mask|=match(v)
 # Default fill (explicitly exclude implicit signed byte, where NUG says all values valid).
 if '_FillValue' not in attrs and dtype.str.lstrip('<>=|') in nc.default_fillvals and dtype.str.lstrip('<>=|')!='i1':
  a=np.array(nc.default_fillvals[dtype.str.lstrip('<>=|')],dtype=dtype)
  if use_unsigned:a=a.view(domain.dtype)
  mask|=match(a.item())
 if 'valid_range' in attrs:
  if 'valid_min' in attrs or 'valid_max' in attrs:return 'conflicting-range',None,None
  a,e=attr('valid_range')
  if e:return e,None,None
  if a.size!=2 or not a.ravel()[0]<=a.ravel()[1]:return 'invalid-range',None,None
  low,high=a.ravel();mask|=(domain<low)|(domain>high)
 else:
  bounds=[]
  for name in ('valid_min','valid_max'):
   if name in attrs:
    a,e=attr(name)
    if e:return e,None,None
    if a.size!=1:return 'invalid-range',None,None
    bounds.append((name,a.item()))
  if len(bounds)==2 and not bounds[0][1]<=bounds[1][1]:return 'invalid-range',None,None
  for name,v in bounds:mask|=(domain<v if name=='valid_min' else domain>v)
 factors=[np.asarray(attrs[n]) for n in ('scale_factor','add_offset') if n in attrs]
 if any(x.size!=1 or x.dtype.kind!='f' or x.dtype.itemsize not in (4,8) or not np.isfinite(x).all() for x in factors):
  return 'scale-offset-type',None,None
 if len(factors)==2 and factors[0].dtype!=factors[1].dtype:return 'scale-offset-mismatch',None,None
 if factors:
  typ=factors[0].dtype
  with np.errstate(over='ignore',invalid='ignore'):
   vals=domain.astype(typ)
   if 'scale_factor' in attrs:vals=np.multiply(vals,np.asarray(attrs['scale_factor'],dtype=typ),dtype=typ)
   if 'add_offset' in attrs:vals=np.add(vals,np.asarray(attrs['add_offset'],dtype=typ),dtype=typ)
 else:vals=domain
 return 'ok',mask,vals
files=list(pathlib.Path('/tmp/zs-netcdf5292-originals').glob('*.nc'))+list(pathlib.Path('/tmp/zs-cdf5346').glob('*.nc'))
rows=[]
for p in sorted(files):
 with nc.Dataset(p)as d:
  for n,v in d.variables.items():
   attrs={k:v.getncattr(k) for k in v.ncattrs() if k in attrnames}
   if v.dtype.kind not in 'iuf' or not attrs and p.parent.name!='zs-cdf5346':continue
   with warnings.catch_warnings(record=True) as warnings_seen:
    warnings.simplefilter('always')
    v.set_auto_maskandscale(False);raw=np.asarray(v[...])
    v.set_auto_maskandscale(True);actual=np.ma.asarray(v[...])
   actualmask=np.ma.getmaskarray(actual);actualvals=np.asarray(actual.data)
   nval=raw.size;flat=raw.reshape(-1);maskflat=actualmask.reshape(-1);sample=np.unique(np.r_[np.arange(min(nval,32)),np.flatnonzero(maskflat)[:32],np.flatnonzero(~maskflat)[:32],np.random.default_rng(5346).choice(nval,min(256,nval),replace=False)]).astype(np.int64) if nval else np.zeros(0,np.int64)
   r={'file':p.name,'var':n,'dtype':raw.dtype.str,'shape':list(raw.shape),'n':nval,'attrs':{k:({'text':a} if isinstance(a,str) else {'dtype':np.asarray(a).dtype.str,'hex':binary(a),'size':int(np.asarray(a).size)}) for k,a in attrs.items()},'sample':sample.tolist(),'raw_hex':binary(flat[sample]),'raw_sha':hashlib.sha256(bytes.fromhex(binary(flat))).hexdigest(),'actual_mask_sha':hashlib.sha256(actualmask.astype(np.uint8).tobytes()).hexdigest(),'actual_valid_sha':hashlib.sha256(bytes.fromhex(binary(actualvals[~actualmask]))).hexdigest(),'actual_mask':[int(x) for x in maskflat[sample]],'actual_dtype':actualvals.dtype.str,'actual_valid_hex':binary(actualvals.reshape(-1)[sample[~maskflat[sample]]]),'warnings':[str(w.message) for w in warnings_seen]}
   for compat in (False,True):
    name='compat' if compat else 'strict'
    status,mask,values=classify(raw,attrs,compat)
    rr={'status':status}
    if status=='ok':
     sameMask=np.array_equal(mask,actualmask);abi=values.dtype.kind==actualvals.dtype.kind and values.dtype.itemsize==actualvals.dtype.itemsize
     sameValues=abi and binary(values[~mask])==binary(actualvals[~actualmask]) if sameMask else False
     rr.update({'mask_equal':bool(sameMask),'value_bits_equal':bool(sameValues),'dtype':values.dtype.str,'mask':[int(x)for x in mask.reshape(-1)[sample]],'valid_hex':binary(values.reshape(-1)[sample[~mask.reshape(-1)[sample]]]),'mask_sha':hashlib.sha256(mask.astype(np.uint8).tobytes()).hexdigest(),'valid_sha':hashlib.sha256(bytes.fromhex(binary(values[~mask]))).hexdigest()})
    r[name]=rr
   rows.append(r);print(p.name,n,nval,r['strict']['status'],r['strict'].get('mask_equal'),r['strict'].get('value_bits_equal'),r['compat']['status'],r['compat'].get('mask_equal'),r['compat'].get('value_bits_equal'),flush=True)
(out/'oracle.json').write_text(json.dumps(rows,separators=(',',':'))+'\n')
