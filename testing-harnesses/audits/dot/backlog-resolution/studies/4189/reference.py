import pathlib,sys,json,hashlib,random,math,gzip,ctypes as C,collections,numpy as np
exec(pathlib.Path('studies/4182/reference.py').read_text().split('root=pathlib.Path(sys.argv[1])',1)[0])
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_long;P=C.c_void_p
lib.ffopen.argtypes=[C.POINTER(P),C.c_char_p,I,C.POINTER(I)]
lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)]
lib.ffpscl.argtypes=[P,C.c_double,C.c_double,C.POINTER(I)]
lib.ffgsv.argtypes=[P,I,C.POINTER(L),C.POINTER(L),C.POINTER(L),P,P,C.POINTER(I),C.POINTER(I)]
lib.ffclos.argtypes=[P,C.POINTER(I)]
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4186/out/result.json').read_text());fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text())
result=[]
for f in mf:
 p=out/f['name'];b=p.read_bytes();assert sha(b)==f['outputSHA'];original=next(q for q in fit['sources'] if q['name']==f['original'])['physical'][f['hdu']];source=(root/f['original']).read_bytes();raw=source[original['data']:original['data']+original['logical']];assert sha(raw)==f['originalRawSHA']
 width=f['bitpix']//8;nx,ny=f['axes'];image=np.frombuffer(raw,dtype='>u'+str(width)).reshape(ny,nx);tx,ty=f['geometry'];gx=math.ceil(nx/tx)
 fptr=P();st=I();typ=I()
 lib.ffopen(C.byref(fptr),str(p).encode(),0,C.byref(st));assert st.value==0
 try:
  lib.ffmahd(fptr,2,C.byref(typ),C.byref(st));assert st.value==0
  lib.ffpscl(fptr,1.,0.,C.byref(st));assert st.value==0
  rng=random.Random(4189);queries=[]
  for kind,wx,wy in [('tiny',4,4),('small',32,32),('medium',128,128),('row',nx,1),('column',1,ny)]:
   for rep in range(12):
    x=min(rng.randrange(nx),max(0,nx-wx));y=min(rng.randrange(ny),max(0,ny-wy));xx=min(nx,x+wx);yy=min(ny,y+wy)
    d=np.empty((yy-y,xx-x),dtype='>u'+str(width));tileCount,compressed,decoded=0,0,0
    for j in range(y//ty,(yy-1)//ty+1):
     for k in range(x//tx,(xx-1)//tx+1):
      r=f['tileRows'][j*gx+k];assert r['row']==j*gx+k
      wire=b[r['offset']:r['offset']+r['wireBytes']];assert sha(wire)==r['wireSHA']
      if f['algo']=='RICE_1':word=uncomp(wire,width,32,r['pixelCount'])
      else:
       v=gzip.decompress(wire);word=np.frombuffer(v,dtype='u1').reshape(width,r['pixelCount']).T.copy().tobytes() if f['algo']=='GZIP_2' else v
      assert sha(word)==r['decodedSHA'];x0,y0=k*tx,j*ty;dx,dy=min(tx,nx-x0),min(ty,ny-y0)
      tile=np.frombuffer(word,dtype=image.dtype).reshape(dy,dx);a,z=max(x,x0),min(xx,x0+dx);c,e=max(y,y0),min(yy,y0+dy)
      d[c-y:e-y,a-x:z-x]=tile[c-y0:e-y0,a-x0:z-x0]
      tileCount+=1;compressed+=len(wire);decoded+=len(word)
    lo=(L*2)(x+1,y+1);hi=(L*2)(xx,yy);inc=(L*2)(1,1);direct=np.empty(d.shape,dtype='=i'+str(width));anynul=I();st=I()
    lib.ffgsv(fptr,{1:12,2:21,4:31}[width],lo,hi,inc,None,P(direct.ctypes.data),C.byref(anynul),C.byref(st))
    assert st.value==0,(f['name'],kind,st.value);expected=direct.astype('>i'+str(width)).tobytes()
    assert d.tobytes()==expected==image[y:yy,x:xx].tobytes(),(f['name'],kind,x,y,xx,yy)
    queries.append(dict(kind=kind,x=x,y=y,width=xx-x,height=yy-y,sha=sha(expected),selectedBytes=d.nbytes,tiles=tileCount,compressedBytes=compressed,decodedTileBytes=decoded,descriptorBytes=tileCount*8))
  result.append(dict(name=f['name'],sourceSHA=f['outputSHA'],algo=f['algo'],queries=queries))
 finally:st=I();lib.ffclos(fptr,C.byref(st))
print(json.dumps(result,separators=(',',':')))
