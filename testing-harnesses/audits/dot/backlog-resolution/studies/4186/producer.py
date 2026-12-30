import ctypes as C,pathlib,sys,json,hashlib
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_long;P=C.c_void_p;CP=C.c_char_p
lib.ffopen.argtypes=[C.POINTER(P),CP,I,C.POINTER(I)]
lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)]
lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)]
lib.fits_set_compression_type.argtypes=[P,I,C.POINTER(I)]
lib.fits_set_tile_dim.argtypes=[P,I,C.POINTER(L),C.POINTER(I)]
lib.fits_img_compress.argtypes=[P,P,C.POINTER(I)]
lib.ffclos.argtypes=[P,C.POINTER(I)]
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text())
rows=[]
for f in fit['sources']:
 if not f['physical']:continue
 for i,h in enumerate(f['physical']):
  if h['kind'] not in ('PRIMARY','IMAGE') or len(h['axes'])!=2 or h['bitpix'] not in (8,16,32) or h['logical']<=50000:continue
  for algo,code in [('RICE_1',11),('GZIP_1',21),('GZIP_2',22)]:
   name=f'{f["name"]}-{i}-{algo}.fits';p=out/name
   src,dst=P(),P();st=I()
   def ok():assert st.value==0,(name,st.value)
   lib.ffopen(C.byref(src),str(root/f['name']).encode(),0,C.byref(st));ok()
   try:
    typ=I();lib.ffmahd(src,i+1,C.byref(typ),C.byref(st));ok()
    lib.ffinit(C.byref(dst),('!'+str(p)).encode(),C.byref(st));ok()
    try:
     lib.fits_set_compression_type(dst,code,C.byref(st));ok()
     dims=(L*2)(64,64);lib.fits_set_tile_dim(dst,2,dims,C.byref(st));ok()
     lib.fits_img_compress(src,dst,C.byref(st));ok()
    finally:st2=I();lib.ffclos(dst,C.byref(st2));assert st2.value==0,(name,st2.value)
   finally:st2=I();lib.ffclos(src,C.byref(st2));assert st2.value==0,(name,st2.value)
   b=p.read_bytes()
   rows.append(dict(name=name,original=f['name'],hdu=i,algo=algo,sourceSHA=f['sha'],outputSHA=hashlib.sha256(b).hexdigest(),bytes=len(b),axes=h['axes'],bitpix=h['bitpix'],originalRawSHA=h['dataSHA']))
print(json.dumps(rows,separators=(',',':')))
