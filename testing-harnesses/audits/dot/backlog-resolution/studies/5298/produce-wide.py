import hashlib,json,os,pathlib
import numpy as np,netCDF4 as nc
root=pathlib.Path('/tmp/zs-netcdf5298-wide');root.mkdir(exist_ok=True)
out=pathlib.Path(__file__).parent/'out'
rows=[]
def create(label,fmt,dimensions,variables,edits):
 p=root/(label+'.nc')
 with nc.Dataset(p,'w',format=fmt) as d:
  d.set_fill_off();d.set_auto_maskandscale(False)
  for name,length in dimensions:d.createDimension(name,length)
  for name,typ,ds in variables:d.createVariable(name,typ,ds,fill_value=False)
  for name,point,value in edits:d.variables[name][point]=value
 stat=p.stat();assert stat.st_blocks*512<8<<20,(label,stat.st_blocks,stat.st_size)
 queries=[]
 with nc.Dataset(p) as d:
  d.set_auto_maskandscale(False)
  for name,point,value in edits:
   a=d.variables[name];x=np.asarray(a[point]);assert int(x)==int(value)
   wire=x.astype(x.dtype.newbyteorder('>'),copy=False).tobytes()
   queries.append({'variable':name,'point':[point],'dtype':str(x.dtype),'value':int(x),'wire_sha':hashlib.sha256(wire).hexdigest()})
 with p.open('rb') as f:head=f.read(4096)
 rows.append({'name':p.name,'bytes':stat.st_size,'allocated':stat.st_blocks*512,'prefix_sha':hashlib.sha256(head).hexdigest(),'queries':queries})
# No fill: actual CDF5 64-bit dimension and CDF2 second/further 64-bit offset.
create('cdf5-wide-dim','NETCDF3_64BIT_DATA',[('wide',4294967311)],[('samples','u1',('wide',))],[('samples',0,17),('samples',4294967295,83),('samples',4294967310,129)])
create('cdf2-wide-single','NETCDF3_64BIT_OFFSET',[('a',2147483659)],[('samples','i2',('a',))],[('samples',0,3),('samples',2147483647,55),('samples',2147483658,-317)])
(out/'wide.json').write_text(json.dumps(rows,indent=2)+'\n')
print(json.dumps(rows,indent=2))
