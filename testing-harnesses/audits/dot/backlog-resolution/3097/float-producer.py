import pathlib,sys,json,hashlib
from osgeo import gdal
import numpy as np
gdal.UseExceptions();root=pathlib.Path(sys.argv[1]);root.mkdir();rows=[];h,w=65,97
yy,xx=np.indices((h,w));base=np.sin(xx/13.)+np.cos(yy/19.)+(xx-yy)*0.0003
for name,bits,endian,planar,tiled,comp,big in [
 ('float32-le-pixel',32,'LITTLE','PIXEL',True,'DEFLATE','NO'),
 ('float32-be-band',32,'BIG','BAND',True,'ZSTD','YES'),
 ('float64-be-pixel',64,'BIG','PIXEL',True,'DEFLATE','NO'),
 ('float64-le-strip',64,'LITTLE','BAND',False,'LZW','NO')]:
 dt='<f'+str(bits//8);ut='<u'+str(bits//8);data=np.stack([base,base*.07+3]).astype(dt);u=data.view(ut)
 special=[0,0x80000000,0x7f800000,0xff800000,0x7fc00123,1,0x807fffff] if bits==32 else [0,0x8000000000000000,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000123,1,0x800fffffffffffff]
 for band in range(2):u[band,0:len(special),band+1]=special
 p=root/(name+'.tif');opts=['COMPRESS='+comp,'PREDICTOR=3','INTERLEAVE='+planar,'ENDIANNESS='+endian,'BIGTIFF='+big,'BLOCKYSIZE=32' if tiled else 'BLOCKYSIZE=17'];opts+=['TILED=YES','BLOCKXSIZE=32'] if tiled else []
 ds=gdal.GetDriverByName('GTiff').Create(str(p),w,h,2,gdal.GDT_Float32 if bits==32 else gdal.GDT_Float64,options=opts)
 for i in range(2):ds.GetRasterBand(i+1).WriteArray(data[i])
 ds=None;r=gdal.Open(str(p));a=r.ReadAsArray().astype(dt);same=bool(np.array_equal(a.view(ut),u));swapped=bool(np.array_equal(a.view(ut),u.byteswap()));assert same or swapped,(name,a.view(ut)[0,:7,1],u[0,:7,1]);ref=a.tobytes();(root/(name+'.raw')).write_bytes(ref);rows.append(dict(file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),logical_sha=hashlib.sha256(ref).hexdigest(),intended_sha=hashlib.sha256(data.tobytes()).hexdigest(),source_matches=same,byteswap_matches=swapped,bits=bits,special_bits=special,shape=[2,h,w]));r=None
print(json.dumps(rows,indent=2))
