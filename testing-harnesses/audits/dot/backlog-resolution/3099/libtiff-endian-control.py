import ctypes as C,pathlib,sys,json,hashlib,numpy as np
from osgeo import gdal
gdal.UseExceptions();lib=C.CDLL("libtiff.so.6");lib.TIFFGetVersion.restype=C.c_char_p
lib.TIFFOpen.argtypes=[C.c_char_p,C.c_char_p];lib.TIFFOpen.restype=C.c_void_p
lib.TIFFClose.argtypes=[C.c_void_p]
lib.TIFFSetField.argtypes=[C.c_void_p,C.c_uint32];lib.TIFFSetField.restype=C.c_int
for fn in [lib.TIFFWriteScanline,lib.TIFFReadScanline]:
 fn.argtypes=[C.c_void_p,C.c_void_p,C.c_uint32,C.c_uint16];fn.restype=C.c_int
root=pathlib.Path(sys.argv[1]);root.mkdir();rows=[];w,h=17,5
for bits in [32,64]:
 dt='<f'+str(bits//8);ut='<u'+str(bits//8);a=np.arange(h*w,dtype=dt).reshape(h,w)/7
 a=a.astype(dt);a.view(ut)[0,:4]=[0,1<<(bits-1),1,0x7fc00123 if bits==32 else 0x7ff8000000000123]
 for endian,mode in [('LE',b'wl'),('BE',b'wb')]:
  for pred in [1,3]:
   p=root/f'{bits}-{endian}-pred{pred}.tif';f=lib.TIFFOpen(str(p).encode(),mode);assert f
   for tag,v in [(256,w),(257,h),(258,bits),(259,8),(262,1),(277,1),(278,h),(284,1),(317,pred),(339,3)]:assert lib.TIFFSetField(f,tag,C.c_uint32(v))==1
   for i in range(h):
    r=a[i].copy();assert lib.TIFFWriteScanline(f,r.ctypes.data,i,0)>=0
   lib.TIFFClose(f)
   f=lib.TIFFOpen(str(p).encode(),b'r');assert f
   q=np.empty_like(a)
   for i in range(h):assert lib.TIFFReadScanline(f,q[i].ctypes.data,i,0)>=0
   lib.TIFFClose(f);ds=gdal.Open(str(p));g=ds.ReadAsArray().astype(dt);assert np.array_equal(g.view(ut),q.view(ut));same=bool(np.array_equal(q.view(ut),a.view(ut)));swap=bool(np.array_equal(q.view(ut),a.view(ut).byteswap()));assert same or swap
   rows.append(dict(file=p.name,sha=hashlib.sha256(p.read_bytes()).hexdigest(),bits=bits,endian=endian,predictor=pred,source_equal=same,swapped_equal=swap))
print(json.dumps(dict(libtiff=lib.TIFFGetVersion().decode().splitlines()[0],gdal=gdal.VersionInfo(),rows=rows),indent=2))
