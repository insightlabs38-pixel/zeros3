import pathlib,sys,json,hashlib,struct
from osgeo import gdal,osr
import numpy as np
root=pathlib.Path(sys.argv[1]);root.mkdir()
gdal.UseExceptions()
gdal.SetConfigOption('GTIFF_POINT_GEO_IGNORE','FALSE')
rows=[]
y,x=np.indices((49,73))
data=(x*101-y*43).astype('int16')
for name,epsg,point,gt,endian,big in [
 ('projected-area',32618,False,(432000,30,0,4532000,0,-30),'LITTLE','NO'),
 ('projected-point',32618,True,(432000,30,0,4532000,0,-30),'BIG','YES'),
 ('rotated-area',32618,False,(432000,30,4,4532000,3,-30),'BIG','NO'),
 ('rotated-point',4326,True,(-120,0.03,0.005,45,0.002,-0.03),'LITTLE','YES'),
 ('no-georef',None,False,None,'LITTLE','NO')]:
 p=root/(name+'.tif')
 d=gdal.GetDriverByName('GTiff').Create(str(p),73,49,1,gdal.GDT_Int16,options=['TILED=YES','BLOCKXSIZE=32','BLOCKYSIZE=32','COMPRESS=DEFLATE','PREDICTOR=2','ENDIANNESS='+endian,'BIGTIFF='+big])
 if epsg:
  s=osr.SpatialReference();s.ImportFromEPSG(epsg);d.SetSpatialRef(s);d.SetGeoTransform(gt);d.SetMetadataItem('AREA_OR_POINT','Point' if point else 'Area')
 d.GetRasterBand(1).WriteArray(data);d=None
 r=gdal.Open(str(p));a=r.ReadAsArray();assert np.array_equal(a,data)
 actual=r.GetGeoTransform(can_return_null=True);assert (actual is None)==(gt is None)
 if gt:assert np.allclose(actual,gt,rtol=0,atol=1e-9)
 s=r.GetSpatialRef();assert (s is None)==(epsg is None)
 if s:assert int(s.GetAuthorityCode(None))==epsg
 rows.append(dict(file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),data_sha=hashlib.sha256(a.astype('<i2').tobytes()).hexdigest(),epsg=epsg,point=point,transform=actual))
 r=None
print(json.dumps(rows,indent=2))
