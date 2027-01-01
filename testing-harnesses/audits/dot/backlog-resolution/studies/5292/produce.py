import hashlib,json,pathlib,sys
import numpy as np
import netCDF4 as nc
root=pathlib.Path('/tmp/zs-netcdf5292-produced');root.mkdir(exist_ok=True)
out=pathlib.Path(__file__).parent/'out'
orig=pathlib.Path('/tmp/zs-netcdf5292-originals')
# Actual meteorological payload; retain original values in the producer controls.
p=orig/'pydata-xarray-data-air_temperature.nc'
with nc.Dataset(p) as ds:
 ds.set_auto_maskandscale(False)
 air=np.asarray(ds.variables['air'][:13,:7,:9],dtype=np.int16)
formats={'cdf1':'NETCDF3_CLASSIC','cdf2':'NETCDF3_64BIT_OFFSET','cdf5':'NETCDF3_64BIT_DATA'}
rows=[]
def receipt(path,fmt,case):
 b=path.read_bytes();rows.append({'name':path.name,'length':len(b),'sha256':hashlib.sha256(b).hexdigest(),'magic':b[:4].hex(),'format':fmt,'case':case})
for short,fmt in formats.items():
 for case in ['multi','single-i1','single-i2','single-char','empty','fixed']:
  path=root/(short+'-'+case+'.nc')
  with nc.Dataset(path,'w',format=fmt) as d:
   d.set_auto_maskandscale(False)
   d.setncattr('source_note','original xarray-data air_temperature.nc source samples')
   d.setncattr('coeffs',np.array([1,-2,4],dtype=np.int16))
   d.createDimension('lat',7);d.createDimension('lon',9);d.createDimension('odd',5)
   if case!='fixed':d.createDimension('time',None)
   if case=='multi' or case=='fixed':
    for k,dt in enumerate(['i1','i2','i4','f4','f8']+(['u1','u2','u4','i8','u8'] if short=='cdf5' else [])):
     dims=('time','lat','lon') if case=='multi' else ('lat','lon')
     v=d.createVariable('v_'+dt,dt,dims)
     vals=(air if case=='multi' else air[0]).astype(dt)
     if dt in ['f4','f8']:vals=vals/np.array(13,dtype=dt)
     if dt=='u8':vals=vals+np.uint64(1<<63)
     if dt=='i8':vals=vals+np.int64(1<<53)
     v.setncattr('units','raw');v[:]=vals
    scalar=d.createVariable('scalar','i4',());scalar.assignValue(-31337)
    ch=d.createVariable('labels','S1',('odd',));ch[:]=np.array(list(b'ABCDE'),dtype=np.uint8).view('S1')
   if case=='multi':
    x=d.createVariable('t','i4',('time',));x[:]=np.arange(13,dtype=np.int32)*137
    q=d.createVariable('flags','i1',('time','odd'));q[:]=np.asarray(air[:,0,:5]%5,dtype='i1')
   elif case.startswith('single-'):
    typ=case.split('-',1)[1];v=d.createVariable('only','S1' if typ=='char' else typ,('time','odd'))
    a=np.asarray(air[:,0,:5],dtype=np.int16)
    if typ=='char':a=(a%26+65).astype(np.uint8).view('S1')
    v[:]=a
   elif case=='empty':
    d.createVariable('no_records','i2',('time','odd'))
  receipt(path,fmt,case)
(out/'produced.json').write_text(json.dumps({'netCDF4':nc.__version__,'netcdf_c':nc.__netcdf4libversion__,'numpy':np.__version__,'source_sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'files':rows},indent=2)+'\n')
print(len(rows),'actual producer files')
