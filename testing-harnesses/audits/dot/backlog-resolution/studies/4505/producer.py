"""Actual integer scale-offset edge controls: widths/sign, fill, constants, full precision."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
setbounds=api('H5Pset_libver_bounds',I,hid,I,I);scale=api('H5Pset_scaleoffset',I,hid,I,I);setfill=api('H5Pset_fill_value',I,hid,hid,P)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[]
for bits in (16,32,64):
 for signed in (False,True):
  lo=-(1<<(bits-1)) if signed else 0;hi=(1<<(bits-1))-1 if signed else (1<<bits)-1
  for requested in (2,5,bits-1):
   mode='explicit'
   for endian in ('LE','BE'):
    dtype=np.dtype(('<' if endian=='LE' else '>')+('i' if signed else 'u')+str(bits//8));ty=glob(f'H5T_STD_{"I" if signed else "U"}{bits}{endian}_g');shape=(6,10);ch=(3,5);fill=-3 if signed else 3
    v=[]
    for i in range(math.prod(shape)):
     if mode=='all-fill':z=fill
     elif mode in ('constant','undefined'):z=7
     elif mode=='fullwidth':z=(lo,hi,fill)[i%3]
     else:z=lo+10+(int(x[i])+i*13)%min(255,hi-lo-20);z=fill if i%7==0 else z
     v.append(z)
    arr=np.asarray(v,dtype=dtype).reshape(shape)
    fn=f'{"I" if signed else "U"}{bits}-{mode}{requested}-{endian}.h5';path=out/fn;ap=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(ap,2,2));fc=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fc,False));f=ck(createfile(str(path).encode(),2,fc,ap));ck(closeprop(fc));ck(closeprop(ap));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(chunk(cp,2,(HS*2)(*ch)));fa=np.asarray([fill],dtype=dtype);ck(setfill(cp,ty,None if mode=='undefined' else C.c_void_p(fa.ctypes.data)));ck(scale(cp,2,requested));sp=ck(createspace(2,(HS*2)(*shape),None));ds=ck(createds(f,b'weather',ty,sp,0,cp,0));ck(write(ds,ty,0,0,0,C.c_void_p(arr.ctypes.data)));ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));ck(closefile(f));data=path.read_bytes()
    f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'weather',0));cp=ck(getprop(ds));fl=U();nv=SZ(32);vals=(U*32)();nm=C.create_string_buffer(32);cfg=U();assert getfilter(cp,0,C.byref(fl),C.byref(nv),vals,len(nm),nm,C.byref(cfg))==6;params=list(vals)[:nv.value];restored=np.zeros_like(arr);readStatus=read(ds,ty,0,0,0,C.c_void_p(restored.ctypes.data));logicalExact=readStatus>=0 and restored.tobytes()==arr.tobytes();inputEquivalent=logicalExact;assert readStatus>=0;chunks=[]
    for r,c in itertools.product(range(0,shape[0],ch[0]),range(0,shape[1],ch[1])):
     pos=(HS*2)(r,c);mask=U();off=HS();size=HS();ck(getinfo(ds,pos,C.byref(mask),C.byref(off),C.byref(size)));b=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,pos,C.byref(mask2),b));wire=b.raw;assert mask.value==mask2.value and wire==data[off.value:off.value+size.value];exp=np.full(ch,fill if mode!='undefined' else 0,dtype=dtype);sl=restored[r:r+ch[0],c:c+ch[1]];exp[:sl.shape[0],:sl.shape[1]]=sl;raw=exp.tobytes();chunks.append(dict(coordinates=[r,c],offset=off.value,wireBytes=len(wire),wireSHA=sha(wire),mask=mask.value,rawHex=raw.hex(),rawSHA=sha(raw)))
    ck(closeprop(cp));ck(closeds(ds));ck(closefile(f));rows.append(dict(file=fn,fileSHA=sha(data),fileBytes=len(data),bits=bits,signed=signed,endian=endian,mode=mode,fill=None if mode=='undefined' else fill,params=params,inputEquivalent=inputEquivalent,logicalExact=True,readStatus=readStatus,requested=requested,chunks=chunks));print(fn,len(chunks),logicalExact,file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
