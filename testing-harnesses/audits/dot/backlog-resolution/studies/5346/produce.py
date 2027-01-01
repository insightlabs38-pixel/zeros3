import pathlib,json,hashlib,netCDF4 as nc,numpy as np,warnings
root=pathlib.Path('/tmp/zs-cdf5346');root.mkdir(exist_ok=True)
out=pathlib.Path(__file__).parent/'out'
def sha(b):return hashlib.sha256(b).hexdigest()
results=[]
for fmt in ('NETCDF3_CLASSIC','NETCDF3_64BIT_OFFSET','NETCDF3_64BIT_DATA'):
 p=root/(fmt+'.nc')
 with nc.Dataset(p,'w',format=fmt) as d:
  d.createDimension('x',16)
  for name,typ,data,attrs,fill in [
   ('short','i2',[-99,-98,-32767,-1,0,1,2,3,4,5,6,7,8,9,32766,32767],{'scale_factor':np.float32(.125),'add_offset':np.float32(273.15),'valid_range':np.array([-98,9],np.int16),'missing_value':np.array([-98,7],np.int16)},np.int16(-99)),
   ('unsigned_short','i2',[-1,-2,-32768,-32767,-99,0,1,2,3,4,5,6,7,8,9,32767],{'_Unsigned':'true','scale_factor':np.float64(.25),'add_offset':np.float64(-5),'valid_range':np.array([0,-2],np.int16),'missing_value':np.array([-2,5],np.int16)},np.int16(-1)),
   ('raw_byte','i1',[-127,-128,-1,0,1,2,3,4,5,6,7,8,9,10,126,127],{},None),
   ('unsigned_byte','i1',[-1,-2,-128,-127,-5,-4,0,1,2,3,4,5,6,7,126,127],{'_Unsigned':'true','missing_value':np.array([-2,5],np.int8)},np.int8(-1)),
   ('float_nan','f4',[np.nan,-0.0,0.0,-1,1,2,3,4,5,6,7,8,9,10,np.inf,-np.inf],{'valid_range':np.array([-1,10],np.float32)},np.float32(np.nan)),
   ('mixed_scale','i2',list(range(16)),{'scale_factor':np.float32(.1),'add_offset':np.float64(1)},None),
   ('bad_range','i2',list(range(16)),{'valid_range':np.array([10,2],np.int16)},None),
  ]:
   v=d.createVariable(name,typ,('x',),fill_value=fill);v.set_auto_maskandscale(False);v[:]=np.asarray(data,dtype=typ);v.setncatts(attrs)
  if fmt=='NETCDF3_64BIT_DATA':
   for name,typ,data,fill in [('uint64','u8',[0,1,2,3,4,5,6,7,2**53,2**53+1,2**63,2**63+1,2**64-3,2**64-2,2**64-1,10],np.uint64(2**64-1)),('int64','i8',[-2**63,-2**63+1,-2**53-1,-2**53,-100,-1,0,1,100,2**53,2**53+1,2**63-3,2**63-2,2**63-1,7,8],np.int64(-2**63+1))]:
    v=d.createVariable(name,typ,('x',),fill_value=fill);v.set_auto_maskandscale(False);v[:]=np.asarray(data,dtype=typ)
 results.append({'name':p.name,'bytes':p.stat().st_size,'sha256':sha(p.read_bytes())})
(out/'producer.json').write_text(json.dumps(results,indent=2)+'\n')
print(nc.__version__,nc.__netcdf4libversion__,len(results))
