import ctypes as C,pathlib,sys,json,hashlib,struct
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_long;P=C.c_void_p;CP=C.c_char_p
lib.ffopen.argtypes=[C.POINTER(P),CP,I,C.POINTER(I)];lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)]
lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)];lib.fits_set_compression_type.argtypes=[P,I,C.POINTER(I)]
lib.fits_set_tile_dim.argtypes=[P,I,C.POINTER(L),C.POINTER(I)];lib.fits_set_quantize_level.argtypes=[P,C.c_float,C.POINTER(I)]
lib.fits_img_compress.argtypes=[P,P,C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)]
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text());rows=[]
def control(w):
 masks={4:[0,0x80000000,1,0x80000001,0x7f800000,0xff800000,0x7fc00001,0x7fc00002,0x7f800001,0x3f800000],
        8:[0,0x8000000000000000,1,0x8000000000000001,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000001,0x7ff8000000000002,0x7ff0000000000001,0x3ff0000000000000]}[w]
 a=b''.join(masks[i%len(masks)].to_bytes(w,'big') for i in range(100))
 def card(k,v):return f'{k:<8}= {v:>20}'.ljust(80).encode()
 h=b''.join([card('SIMPLE','T'),card('BITPIX',str(-8*w)),card('NAXIS','2'),card('NAXIS1','10'),card('NAXIS2','10'),b'END'.ljust(80)]).ljust(2880)
 p=out/f'control-f{w}.source.fits';p.write_bytes(h+a.ljust(2880,b'\0'))
 return dict(name=p.name,sha=sha(p.read_bytes()),physical=[dict(kind='PRIMARY',axes=[10,10],bitpix=-8*w,logical=len(a),data=2880,dataSHA=sha(a),groups=False)],control=True)
fit['sources'] += [control(4),control(8)]
for f in fit['sources']:
 if not f['physical']:continue
 for i,h in enumerate(f['physical']):
  if h['kind'] not in ('PRIMARY','IMAGE') or len(h['axes']) not in (2,3) or h['bitpix'] not in (-32,-64) or (h['logical']<=20000 and not f.get('control')) or h['groups']:continue
  for algo,code in [('GZIP_1',21),('GZIP_2',22)]:
   name=f'{f["name"]}-{i}-{algo}.fits';p=out/name
   src,dst=P(),P();st=I()
   def ok():assert st.value==0,(name,st.value)
   path=(out if f.get('control') else root)/f['name']
   lib.ffopen(C.byref(src),str(path).encode(),0,C.byref(st));ok()
   try:
    typ=I();lib.ffmahd(src,i+1,C.byref(typ),C.byref(st));ok()
    lib.ffinit(C.byref(dst),('!'+str(p)).encode(),C.byref(st));ok()
    try:
     lib.fits_set_compression_type(dst,code,C.byref(st));ok()
     dims=(L*len(h['axes']))(*([64,64]+[1]*(len(h['axes'])-2)));lib.fits_set_tile_dim(dst,len(h['axes']),dims,C.byref(st));ok()
     lib.fits_set_quantize_level(dst,0.,C.byref(st));ok()
     lib.fits_img_compress(src,dst,C.byref(st));ok()
    finally:st2=I();lib.ffclos(dst,C.byref(st2));assert st2.value==0,(name,st2.value)
   finally:st2=I();lib.ffclos(src,C.byref(st2));assert st2.value==0,(name,st2.value)
   b=p.read_bytes();rows.append(dict(name=name,original=f['name'],hdu=i,algo=algo,sourceSHA=f['sha'],outputSHA=sha(b),bytes=len(b),axes=h['axes'],bitpix=h['bitpix'],originalRawSHA=h['dataSHA'],rawOffset=h['data'],rawBytes=h['logical'],control=bool(f.get('control'))))
print(json.dumps(rows,separators=(',',':')))
