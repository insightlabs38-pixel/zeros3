"""Actual HDF5 atomic Nbit precision/offset controls from weather codes."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
setbounds=api('H5Pset_libver_bounds',I,hid,I,I);nbit=api('H5Pset_nbit',I,hid);copytype=api('H5Tcopy',hid,hid);closetype=api('H5Tclose',I,hid);precision=api('H5Tset_precision',I,hid,SZ);offset=api('H5Tset_offset',I,hid,SZ);pad=api('H5Tset_pad',I,hid,I,I)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[]
for bits in (8,16,32,64):
 for signed in (False,True):
  for prec,off,padding in ((bits-2,1,0),(1,bits-1,0),(bits,0,0),(bits-3,2,1)):
   for endian in ('LE','BE'):
    dtype=np.dtype(('<' if endian=='LE' else '>')+('i' if signed else 'u')+str(bits//8));native=glob(f'H5T_STD_{"I" if signed else "U"}{bits}{endian}_g');ty=ck(copytype(native));ck(precision(ty,prec));ck(offset(ty,off));ck(pad(ty,padding,padding));shape=(6,10);ch=(3,5)
    vals=[]
    for i in range(math.prod(shape)):
     z=int(x[i])% (1<<prec)
     if signed:z-=1<<(prec-1)
     vals.append(z)
    num=np.asarray(vals,dtype=dtype).reshape(shape);fn=f'{"I" if signed else "U"}{bits}-p{prec}-o{off}-pad{padding}-{endian}.h5';path=out/fn
    ap=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(ap,2,2));fc=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fc,False));f=ck(createfile(str(path).encode(),2,fc,ap));ck(closeprop(fc));ck(closeprop(ap));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(chunk(cp,2,(HS*2)(*ch)));ck(nbit(cp));sp=ck(createspace(2,(HS*2)(*shape),None));ds=ck(createds(f,b'weather',ty,sp,0,cp,0));ck(write(ds,native,0,0,0,C.c_void_p(num.ctypes.data)));ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));ck(closefile(f));data=path.read_bytes()
    f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'weather',0));cp=ck(getprop(ds));fl=U();nv=SZ(32);vs=(U*32)();nm=C.create_string_buffer(32);cfg=U();assert getfilter(cp,0,C.byref(fl),C.byref(nv),vs,len(nm),nm,C.byref(cfg))==5;params=list(vs)[:nv.value]
    recovered=np.zeros_like(num);ck(read(ds,native,0,0,0,C.c_void_p(recovered.ctypes.data)));assert recovered.tobytes()==num.tobytes();stored=np.zeros(shape,dtype=f'V{bits//8}');ck(read(ds,ty,0,0,0,C.c_void_p(stored.ctypes.data)));chunks=[]
    for r,c in itertools.product(range(0,shape[0],ch[0]),range(0,shape[1],ch[1])):
     pos=(HS*2)(r,c);mask=U();addr=HS();size=HS();ck(getinfo(ds,pos,C.byref(mask),C.byref(addr),C.byref(size)));buf=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,pos,C.byref(mask2),buf));wire=buf.raw;assert mask.value==mask2.value and wire==data[addr.value:addr.value+size.value];raw=stored[r:r+3,c:c+5].tobytes();chunks.append(dict(coordinates=[r,c],offset=addr.value,wireBytes=len(wire),wireSHA=sha(wire),mask=mask.value,rawSHA=sha(raw),rawHex=raw.hex()))
    ck(closeprop(cp));ck(closeds(ds));ck(closefile(f));ck(closetype(ty));rows.append(dict(file=fn,fileSHA=sha(data),fileBytes=len(data),bits=bits,signed=signed,precision=prec,offset=off,padding=padding,endian=endian,params=params,chunks=chunks,numericSHA=sha(num.tobytes())));print(fn,len(chunks),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
