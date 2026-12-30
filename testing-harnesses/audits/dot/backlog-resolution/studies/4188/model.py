import ctypes as C,pathlib,sys,json,hashlib,collections
import numpy as np
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_long;LL=C.c_longlong;P=C.c_void_p;CP=C.c_char_p
lib.ffopen.argtypes=[C.POINTER(P),CP,I,C.POINTER(I)];lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)]
lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)];lib.fits_set_compression_type.argtypes=[P,I,C.POINTER(I)]
lib.fits_set_tile_dim.argtypes=[P,I,C.POINTER(L),C.POINTER(I)];lib.fits_set_hcomp_scale.argtypes=[P,C.c_float,C.POINTER(I)]
lib.fits_img_compress.argtypes=[P,P,C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)]
lib.ffpscl.argtypes=[P,C.c_double,C.c_double,C.POINTER(I)]
lib.ffgpv.argtypes=[P,I,LL,LL,P,P,C.POINTER(I),C.POINTER(I)]
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text());base=json.loads(pathlib.Path('studies/4186/out/fixture-manifest.json').read_text());results=[]
def sha(x):return hashlib.sha256(x).hexdigest()
for f in fit['sources']:
 if not f['physical']:continue
 for i,h in enumerate(f['physical']):
  if h['kind'] not in ('PRIMARY','IMAGE') or len(h['axes'])!=2 or h['bitpix'] not in (8,16,32) or h['logical']<=50000:continue
  b=(root/f['name']).read_bytes();raw=b[h['data']:h['data']+h['logical']];w=h['bitpix']//8
  a=np.frombuffer(raw,dtype='>i'+str(w));lo,hi=int(a.min()),int(a.max())
  for algo,code in [('HCOMPRESS_1',41),('PLIO_1',31)]:
   q=dict(file=f['name'],hdu=i,algo=algo,rawSHA=sha(raw),range=[lo,hi])
   if algo=='PLIO_1' and (lo<0 or hi>(1<<24)-1):results.append(dict(**q,status='ineligible stored word range'));continue
   name=f'{f["name"]}-{i}-{algo}.fits';p=out/name
   src,dst=P(),P();st=I();typ=I()
   def ok():
    if st.value:raise ValueError(st.value)
   try:
    lib.ffopen(C.byref(src),str(root/f['name']).encode(),0,C.byref(st));ok()
    lib.ffmahd(src,i+1,C.byref(typ),C.byref(st));ok()
    lib.ffinit(C.byref(dst),('!'+str(p)).encode(),C.byref(st));ok()
    lib.fits_set_compression_type(dst,code,C.byref(st));ok()
    dims=(L*2)(64,64);lib.fits_set_tile_dim(dst,2,dims,C.byref(st));ok()
    if algo=='HCOMPRESS_1':lib.fits_set_hcomp_scale(dst,0,C.byref(st));ok()
    lib.fits_img_compress(src,dst,C.byref(st));ok()
   except ValueError as e:
    results.append(dict(**q,status='producer refused',cfitsioStatus=e.args[0]));continue
   finally:
    for z in (src,dst):
     if z.value:st2=I();lib.ffclos(z,C.byref(st2))
   z=P();st=I()
   try:
    lib.ffopen(C.byref(z),str(p).encode(),0,C.byref(st));ok();lib.ffmahd(z,2,C.byref(typ),C.byref(st));ok()
    lib.ffpscl(z,1.,0.,C.byref(st));ok();d=np.empty(len(a),dtype='=i'+str(w));anynul=I()
    lib.ffgpv(z,{1:12,2:21,4:31}[w],1,len(a),None,P(d.ctypes.data),C.byref(anynul),C.byref(st));ok()
    actual=d.astype('>i'+str(w)).tobytes();same=actual==raw
    q.update(status='exact' if same else 'not raw-exact',bytes=p.stat().st_size,sha=sha(p.read_bytes()),decodedSHA=sha(actual),differentWords=int(np.count_nonzero(d.astype('>i'+str(w))!=a)),sameGeometryRICE=next(x['bytes'] for x in base if x['original']==f['name'] and x['hdu']==i and x['algo']=='RICE_1'),sameGeometryGZIP2=next(x['bytes'] for x in base if x['original']==f['name'] and x['hdu']==i and x['algo']=='GZIP_2'))
    results.append(q)
   except ValueError as e:results.append(dict(**q,status='decode refused',cfitsioStatus=e.args[0]))
   finally:
    if z.value:st2=I();lib.ffclos(z,C.byref(st2))
print(json.dumps(results,indent=2))
