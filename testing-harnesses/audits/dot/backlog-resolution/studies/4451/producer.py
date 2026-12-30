"""Actual GRIB values and signed/IEEE representation holdouts through HDF5 SZIP."""
import ctypes as C, hashlib, json, pathlib, sys, math
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')])
h=C.CDLL('libhdf5_serial.so.310');hid=C.c_longlong;U=C.c_uint;SZ=C.c_size_t;HS=C.c_ulonglong;P=C.c_void_p;I=C.c_int
def api(name,result,*args):
 f=getattr(h,name);f.restype=result;f.argtypes=args;return f
def ck(v):
 assert v>=0,v;return v
ck(h.H5open());ver=[U(),U(),U()];ck(h.H5get_libversion(*[C.byref(v) for v in ver]));version='.'.join(str(v.value) for v in ver)
glob=lambda n:hid.in_dll(h,n).value
createfile=api('H5Fcreate',hid,C.c_char_p,U,hid,hid);openfile=api('H5Fopen',hid,C.c_char_p,U,hid);closefile=api('H5Fclose',I,hid)
createprop=api('H5Pcreate',hid,hid);closeprop=api('H5Pclose',I,hid);chunk=api('H5Pset_chunk',I,hid,I,C.POINTER(HS));szip=api('H5Pset_szip',I,hid,U,U);track=api('H5Pset_obj_track_times',I,hid,C.c_bool)
createspace=api('H5Screate_simple',hid,I,C.POINTER(HS),C.POINTER(HS));closespace=api('H5Sclose',I,hid)
createds=api('H5Dcreate2',hid,hid,C.c_char_p,hid,hid,hid,hid,hid);opends=api('H5Dopen2',hid,hid,C.c_char_p,hid);closeds=api('H5Dclose',I,hid)
write=api('H5Dwrite',I,hid,hid,hid,hid,hid,P);read=api('H5Dread',I,hid,hid,hid,hid,hid,P);getprop=api('H5Dget_create_plist',hid,hid)
getfilter=api('H5Pget_filter2',I,hid,U,C.POINTER(U),C.POINTER(SZ),C.POINTER(U),SZ,C.c_char_p,C.POINTER(U))
getinfo=api('H5Dget_chunk_info_by_coord',I,hid,C.POINTER(HS),C.POINTER(U),C.POINTER(HS),C.POINTER(HS))
readchunk=api('H5Dread_chunk',I,hid,hid,C.POINTER(HS),C.POINTER(U),P)
libsz=C.CDLL('libsz.so.2')
class Params(C.Structure):_fields_=[('options_mask',I),('bits_per_pixel',I),('pixels_per_block',I),('pixels_per_scanline',I)]
for name in ('SZ_BufftoBuffCompress','SZ_BufftoBuffDecompress'):
 f=getattr(libsz,name);f.argtypes=[P,C.POINTER(SZ),P,SZ,C.POINTER(Params)];f.restype=I
def szcall(data,n,p,decode):
 ib=C.create_string_buffer(data);ob=C.create_string_buffer(n);size=SZ(n);f=libsz.SZ_BufftoBuffDecompress if decode else libsz.SZ_BufftoBuffCompress;status=f(ob,C.byref(size),ib,len(data),C.byref(p));return status,ob.raw[:size.value]
rows=[]
for qi,q in enumerate(json.load(open('studies/4408/out/result.json'))['rows']):
 source=(root/q['file']).read_bytes();assert sha(source)==q['sourceSHA'];z=source[q['wireOffset']:q['wireOffset']+q['wireBytes']]
 w=q['width'];stride=1 if w<=8 else 2 if w<=16 else 3 if w<=24 else 4
 raw,_=aec_call(z,q['count']*stride,w,q['block'],q['rsi'],q['flags'],True)
 x=np.asarray([int.from_bytes(raw[i:i+stride],'big') for i in range(0,len(raw),stride)],dtype=np.uint32)
 assert sha(x.astype('>u4').tobytes())==q['codeSHA']
 if len(x)<1024:continue
 values=(np.ldexp(x.astype(np.float64),q["binary"])+q["ref"])*10.0**(-q["decimal"]);assert sha(values.astype(">f8").tobytes())==q["valueSHA"]
 for mode,block,shape,kind,bits in [(32,8,(16,128),"F",64),(32,10,(13,73),"F",32),(32,32,(17,131),"I",64),(4,16,(16,128),"I",64)]:
  cols=173 if shape[1]!=128 else 128;nrow=max(shape[0],(len(x)+cols-1)//cols);total=nrow*cols;arr=np.zeros(total,dtype=np.float64 if kind=="F" else np.int64);arr[:len(x)]=values if kind=="F" else x.astype(np.int64)-(1<<int(q["width"]-1));arr=arr.reshape(nrow,cols)
  for endian in ('LE','BE'):
   dtype=np.dtype(('<' if endian=='LE' else '>')+('f' if kind=='F' else 'i')+str(bits//8));arr0=arr.astype(dtype);ty=glob(f'H5T_IEEE_F{bits}{endian}_g' if kind=='F' else f'H5T_STD_I{bits}{endian}_g')
   fn=f'{qi}-{kind}{bits}-{mode}-{block}-{shape[0]}x{shape[1]}-{endian}.h5';path=out/fn
   f=ck(createfile(str(path).encode(),2,0,0));p=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(p,False));ck(chunk(p,2,(HS*2)(*shape)));ck(szip(p,mode,block));space=ck(createspace(2,(HS*2)(nrow,cols),None));ds=ck(createds(f,b'weather',ty,space,0,p,0));ck(write(ds,ty,0,0,0,C.c_void_p(arr0.ctypes.data)));ck(closeds(ds));ck(closespace(space));ck(closeprop(p));ck(closefile(f))
   f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'weather',0));p=ck(getprop(ds));fl=U();nv=SZ(16);vals=(U*16)();name=C.create_string_buffer(32);cfg=U();assert getfilter(p,0,C.byref(fl),C.byref(nv),vals,len(name),name,C.byref(cfg))==4
   params=list(vals)[:nv.value];assert len(params)==4,params
   restored=np.zeros_like(arr0);ck(read(ds,ty,0,0,0,C.c_void_p(restored.ctypes.data)));assert restored.tobytes()==arr0.tobytes()
   chunks=[];filebytes=path.read_bytes()
   for r in range(0,nrow,shape[0]):
    for c in range(0,cols,shape[1]):
     loc=(HS*2)(r,c);mask=U();offset=HS();size=HS();ck(getinfo(ds,loc,C.byref(mask),C.byref(offset),C.byref(size)));assert size.value>0
     dst=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,loc,C.byref(mask2),dst));wire=dst.raw;assert mask2.value==mask.value and filebytes[offset.value:offset.value+size.value]==wire
     exp=np.zeros(shape,dtype=dtype);sl=arr0[r:r+shape[0],c:c+shape[1]];exp[:sl.shape[0],:sl.shape[1]]=sl;raw=exp.tobytes()
     if mask.value&1:assert wire==raw;exact=True;header=0
     else:
      header=int.from_bytes(wire[:4],'little');assert header==len(raw)
      p0=Params(params[0],params[2],params[1],params[3]);status,decoded=szcall(wire[4:],len(raw),p0,True);assert status==0 and decoded==raw,(fn,r,c,params,status,len(decoded))
      status,encoded=szcall(raw,len(raw)*3+65536,p0,False);assert status==0;exact=encoded==wire[4:]
     chunks.append(dict(row=r,col=c,offset=offset.value,wireBytes=len(wire),wireSHA=sha(wire),rawBytes=len(raw),rawSHA=sha(raw),mask=mask.value,header=header,externalExact=exact))
   ck(closeprop(p));ck(closeds(ds));ck(closefile(f))
   rows.append(dict(file=fn,source=q['file'],sourceSHA=q['sourceSHA'],fileSHA=sha(filebytes),fileBytes=len(filebytes),shape=[nrow,cols],chunk=list(shape),bits=bits,endian=endian,kind=kind,params=params,valueSHA=sha(restored.tobytes()),chunks=chunks))
   print(fn,params,len(chunks),file=sys.stderr,flush=True)
print(json.dumps(dict(version=version,rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),rawBytes=sum(c['rawBytes'] for r in rows for c in r['chunks']),exact=sum(c['externalExact'] for r in rows for c in r['chunks']),skipped=sum(bool(c['mask']&1) for r in rows for c in r['chunks'])),separators=(',',':')))
