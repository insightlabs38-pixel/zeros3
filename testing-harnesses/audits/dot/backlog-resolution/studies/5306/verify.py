import hashlib,json,pathlib,sys
import numpy as np,netCDF4 as nc
out=pathlib.Path(sys.argv[1]);sources=pathlib.Path('/tmp/zs-cdf5306');rows=json.loads((out/'native.json').read_bytes())
for r in rows:
 a=sources/(r['Label'].split('-')[1]+'.nc');b=out/(r['Label']+'-'+r['Mode']+'.nc')
 assert hashlib.sha256(b.read_bytes()).hexdigest()==r['TargetSHA']==hashlib.sha256(a.read_bytes()).hexdigest()
 with nc.Dataset(a) as original,nc.Dataset(b) as candidate:
  original.set_auto_maskandscale(False);candidate.set_auto_maskandscale(False)
  assert list(original.variables)==list(candidate.variables)
  assert [(k,len(v)) for k,v in original.dimensions.items()]==[(k,len(v)) for k,v in candidate.dimensions.items()]
  for k in original.variables:assert np.array_equal(original.variables[k][:],candidate.variables[k][:])
  for k in original.ncattrs():assert original.getncattr(k)==candidate.getncattr(k)
  r["official_variables"]=len(original.variables)
print(json.dumps(rows,indent=2))
