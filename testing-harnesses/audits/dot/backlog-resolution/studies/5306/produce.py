import hashlib,json,pathlib,shutil
import numpy as np,netCDF4 as nc
root=pathlib.Path('/tmp/zs-cdf5306');root.mkdir(exist_ok=True)
src=pathlib.Path('/tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc')
out=pathlib.Path(__file__).parent/'out'
with nc.Dataset(src) as ds:
 ds.set_auto_maskandscale(False);air=np.asarray(ds.variables['air'][:]);lat=np.asarray(ds.variables['lat'][:]);lon=np.asarray(ds.variables['lon'][:]);time=np.asarray(ds.variables['time'][:])
n=len(time);assert n==2920
p=root/'v0.nc'
with nc.Dataset(p,'w',format='NETCDF3_64BIT_OFFSET') as d:
 d.set_auto_maskandscale(False)
 d.createDimension('time',None);d.createDimension('lat',len(lat));d.createDimension('lon',len(lon))
 d.createVariable('lat','f4',('lat',))[:]=lat
 d.createVariable('lon','f4',('lon',))[:]=lon
 d.createVariable('time','f8',('time',))[:n//2]=time[:n//2]
 d.createVariable('air','i2',('time','lat','lon'))[:n//2]=air[:n//2]
 d.setncattr('source','xarray-data air_temperature.nc raw values')
shutil.copyfile(p,root/'v1.nc')
with nc.Dataset(root/'v1.nc','a') as d:
 d.set_auto_maskandscale(False);d.variables['time'][n//2:]=time[n//2:];d.variables['air'][n//2:]=air[n//2:]
shutil.copyfile(root/'v1.nc',root/'v2.nc')
with nc.Dataset(root/'v2.nc','a') as d:
 d.setncattr('provenance_description',('original meteorological observation metadata; source-preserving archive. '*2048))
shutil.copyfile(root/'v2.nc',root/'v3.nc')
with nc.Dataset(root/'v3.nc','a') as d:
 d.set_auto_maskandscale(False)
 for row in (37,n-5):d.variables['air'][row,5:8,9:15]=air[row,5:8,9:15]+7
rows=[]
for i in range(4):
 p=root/f'v{i}.nc';b=p.read_bytes()
 with nc.Dataset(p) as d:
  d.set_auto_maskandscale(False);expect=air[:n//2].copy() if i==0 else air.copy()
  if i==3:
   for row in (37,n-5):expect[row,5:8,9:15]+=7
  assert np.array_equal(d.variables['air'][:],expect);assert np.array_equal(d.variables['time'][:],time[:len(expect)])
 rows.append({'name':p.name,'bytes':len(b),'sha256':hashlib.sha256(b).hexdigest(),'records':len(expect)})
(out/'producer.json').write_text(json.dumps(rows,indent=2)+'\n')
print(json.dumps(rows,indent=2))
