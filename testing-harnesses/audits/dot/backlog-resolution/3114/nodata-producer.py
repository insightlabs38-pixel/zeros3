import pathlib,sys,json,hashlib,math
from osgeo import gdal
import numpy as np
gdal.UseExceptions();root=pathlib.Path(sys.argv[1]);root.mkdir();w,h=73,49;rows=[]
for name,typ,dt,nodata in [('i16-negative',gdal.GDT_Int16,'<i2',-9999),('u16-max',gdal.GDT_UInt16,'<u2',65535),('f32-nan',gdal.GDT_Float32,'<f4',float('nan')),('f64-fraction',gdal.GDT_Float64,'<f8',-1.25),('i16-absent',gdal.GDT_Int16,'<i2',None)]:
 p=root/(name+'.tif');d=gdal.GetDriverByName('GTiff').Create(str(p),w,h,1,typ,options=['TILED=YES','BLOCKXSIZE=32','BLOCKYSIZE=32','SPARSE_OK=YES','COMPRESS=DEFLATE','PREDICTOR=1'])
 band=d.GetRasterBand(1)
 if nodata is not None:band.SetNoDataValue(nodata)
 y,x=np.indices((32,32));v=(x+y+1).astype(dt);band.WriteArray(v,0,0);band=None;d=None
 ds=gdal.Open(str(p));z=ds.ReadAsArray().astype(dt);a=np.full((h,w),0 if nodata is None else nodata,dtype=dt);a[:32,:32]=v
 assert np.array_equal(z,a,equal_nan=True)
 if nodata is not None and not math.isnan(nodata):assert z.tobytes()==a.tobytes()
 rows.append(dict(file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),data_sha=hashlib.sha256(z.tobytes()).hexdigest(),nodata=None if nodata is None else str(nodata),dtype=dt,missing_bits=z[0,40:41].tobytes().hex()));ds=None
print(json.dumps(rows,indent=2))
