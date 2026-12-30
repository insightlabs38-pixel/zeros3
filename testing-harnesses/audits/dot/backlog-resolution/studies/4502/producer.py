"""Actual HDF5 Nbit compound/array trees with mixed precision and no-op fields."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools,struct
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
setbounds=api('H5Pset_libver_bounds',I,hid,I,I);nbit=api('H5Pset_nbit',I,hid);copytype=api('H5Tcopy',hid,hid);closetype=api('H5Tclose',I,hid);precision=api('H5Tset_precision',I,hid,SZ);offset=api('H5Tset_offset',I,hid,SZ);pad=api('H5Tset_pad',I,hid,I,I);createType=api('H5Tcreate',hid,I,SZ);insert=api('H5Tinsert',I,hid,C.c_char_p,SZ,hid);arrayType=api('H5Tarray_create2',hid,hid,U,C.POINTER(HS));typeSize=api('H5Tget_size',SZ,hid);setsize=api('H5Tset_size',I,hid,SZ)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
u16=ck(copytype(glob('H5T_STD_U16LE_g')));ck(precision(u16,9));ck(offset(u16,2));ck(pad(u16,0,0))
i32=ck(copytype(glob('H5T_STD_I32BE_g')));ck(precision(i32,23));ck(offset(i32,4));ck(pad(i32,0,0))
str3=ck(copytype(glob('H5T_C_S1_g')));ck(setsize(str3,3))
arr3=ck(arrayType(u16,1,(HS*1)(3)));arrNested=ck(arrayType(arr3,1,(HS*1)(2)))
comp=ck(createType(6,20));ck(insert(comp,b'a',0,u16));ck(insert(comp,b'b',4,i32));ck(insert(comp,b'c',10,arr3));ck(insert(comp,b'd',17,str3))
compArray=ck(arrayType(comp,1,(HS*1)(2)))
outer=ck(createType(6,56));ck(insert(outer,b'a',0,compArray));ck(insert(outer,b'b',42,arrNested))
def uv(i):return ((int(x[i])&511)<<2).to_bytes(2,'little')
def iv(i):return ((int(x[i])&((1<<23)-1))<<4).to_bytes(4,'big')
def ar(i):return b''.join(uv(i+j) for j in range(3))
def cv(i):
 z=bytearray(20);z[0:2]=uv(i);z[4:8]=iv(i+1);z[10:16]=ar(i+2);z[17:20]=bytes([65+i%26,66+i%23,67+i%17]);return bytes(z)
def cav(i):return cv(i)+cv(i+10)
def ov(i):
 z=bytearray(56);z[:40]=cav(i);z[42:54]=ar(i+20)+ar(i+23);return bytes(z)
rows=[]
for name,ty,fnc in [('array3',arr3,ar),('nested-array',arrNested,lambda i: ar(i)+ar(i+3)),('compound',comp,cv),('array-compound',compArray,cav),('nested-compound',outer,ov)]:
  elem=typeSize(ty);shape=(6,10);ch=(3,5);raw=b''.join(fnc(i*31) for i in range(math.prod(shape)));assert len(raw)==elem*math.prod(shape);arr=np.frombuffer(raw,dtype=f'V{elem}').copy().reshape(shape);fn=name+'.h5';path=out/fn
  ap=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(ap,2,2));fc=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fc,False));f=ck(createfile(str(path).encode(),2,fc,ap));ck(closeprop(fc));ck(closeprop(ap));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(chunk(cp,2,(HS*2)(*ch)));ck(nbit(cp));sp=ck(createspace(2,(HS*2)(*shape),None));ds=ck(createds(f,b'weather',ty,sp,0,cp,0));ck(write(ds,ty,0,0,0,C.c_void_p(arr.ctypes.data)));ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));ck(closefile(f));data=path.read_bytes()
  f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'weather',0));cp=ck(getprop(ds));fl=U();nv=SZ(128);vals=(U*128)();nm=C.create_string_buffer(32);cfg=U();assert getfilter(cp,0,C.byref(fl),C.byref(nv),vals,len(nm),nm,C.byref(cfg))==5;params=list(vals)[:nv.value];restored=np.zeros_like(arr);status=read(ds,ty,0,0,0,C.c_void_p(restored.ctypes.data));logicalExact=status>=0 and restored.tobytes()==arr.tobytes();chunks=[]
  for r,c in itertools.product(range(0,shape[0],ch[0]),range(0,shape[1],ch[1])):
   pos=(HS*2)(r,c);mask=U();off=HS();size=HS();ck(getinfo(ds,pos,C.byref(mask),C.byref(off),C.byref(size)));buf=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,pos,C.byref(mask2),buf));wire=buf.raw;assert mask.value==mask2.value and wire==data[off.value:off.value+size.value];raw=arr[r:r+3,c:c+5].tobytes();chunks.append(dict(coordinates=[r,c],offset=off.value,wireBytes=len(wire),wireSHA=sha(wire),mask=mask.value,rawSHA=sha(raw),rawHex=raw.hex()))
  ck(closeprop(cp));ck(closeds(ds));ck(closefile(f));rows.append(dict(file=fn,fileSHA=sha(data),params=params,logicalExact=logicalExact,readStatus=status,elementBytes=elem,chunks=chunks));print(fn,params,file=sys.stderr,flush=True)
for t in (outer,compArray,comp,arrNested,arr3,str3,i32,u16):ck(closetype(t))
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
