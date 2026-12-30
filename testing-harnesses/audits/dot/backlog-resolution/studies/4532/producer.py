"""External HDF5 variable-length numeric and UTF-8 text descriptors, source-derived."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
setbounds=api('H5Pset_libver_bounds',I,hid,I,I);tvlen=api('H5Tvlen_create',hid,hid);tcopy=api('H5Tcopy',hid,hid);tsize=api('H5Tset_size',I,hid,SZ);tcset=api('H5Tset_cset',I,hid,I);tclose=api('H5Tclose',I,hid);offset=api('H5Dget_offset',HS,hid);storage=api('H5Dget_storage_size',HS,hid);reclaim=api('H5Treclaim',I,hid,hid,hid,P)
class VLen(C.Structure):_fields_=[('len',SZ),('p',P)]
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[];nn=1025
for modern,mode,endian in itertools.product((0,1),('numeric','text'),('LE',)):
 if mode=='text' and endian=='BE':continue
 pfile=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(pfile,2,2) if modern else setbounds(pfile,0,1));fcpl=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fcpl,False));fn=f'm{modern}-{mode}-{endian}.h5';p=out/fn;f=ck(createfile(str(p).encode(),2,fcpl,pfile));ck(closeprop(fcpl));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));sp=ck(createspace(1,(HS*1)(nn),None))
 values=[];keep=[]
 if mode=='numeric':
  ty=ck(tvlen(glob(f'H5T_STD_U16{endian}_g')));dtype=np.dtype(('<' if endian=='LE' else '>')+'u2');data=(VLen*nn)()
  for i in range(nn):
   count=(i*29)%321;start=(i*117)%(len(x)-count);v=x[start:start+count].astype(dtype);keep.append(v);data[i].len=count;data[i].p=v.ctypes.data if count else None;values.append(v.tobytes())
 else:
  ty=ck(tcopy(glob('H5T_C_S1_g')));ck(tsize(ty,SZ(-1)));ck(tcset(ty,1));data=(C.c_char_p*nn)()
  for i in range(nn):
   count=(i*7)%91;start=(i*37)%(len(x)-count);v=('天气:'+','.join(str(int(y)) for y in x[start:start+count])).encode() if count else b'';data[i]=v;values.append(v);keep.append(v)
 ds=ck(createds(f,b'weather',ty,sp,0,cp,0));ck(write(ds,ty,0,0,0,data))
 # Real full overwrite reuses or frees global heap objects; final stored
 # shape remains identical. Explicitly change every fifth value.
 for i in range(0,nn,5):
  if mode=='numeric':
   count=(i*11+23)%211;start=(i*179)%(len(x)-count);v=x[start:start+count].astype(dtype);keep.append(v);data[i].len=count;data[i].p=v.ctypes.data if count else None;values[i]=v.tobytes()
  else:
   v=('更新:'+str(int(x[(i*179)%len(x)]))).encode() if i%2 else b'';keep.append(v);data[i]=v;values[i]=v
 ck(write(ds,ty,0,0,0,data));ck(closeds(ds));ck(closeprop(cp));ck(closefile(f));ck(closeprop(pfile));b=p.read_bytes()
 f=ck(openfile(str(p).encode(),0,0));ds=ck(opends(f,b'weather',0));actual=(VLen*nn)() if mode=='numeric' else (C.c_char_p*nn)();ck(read(ds,ty,0,0,0,actual));outvalues=[]
 for i in range(nn):
  v=C.string_at(actual[i].p,actual[i].len*2) if mode=='numeric' and actual[i].len else b'' if mode=='numeric' else actual[i] or b'';assert v==values[i];outvalues.append(dict(index=i,bytes=len(v),sha=sha(v),hex=v.hex()))
 ck(reclaim(ty,sp,0,actual));off=offset(ds);n=storage(ds);assert off!=(1<<64)-1 and n==nn*16;descriptor=b[off:off+n];rows.append(dict(file=fn,fileSHA=sha(b),fileBytes=len(b),modern=bool(modern),mode=mode,endian=endian,count=nn,offset=off,descriptorBytes=n,descriptorSHA=sha(descriptor),values=outvalues));ck(closeds(ds));ck(closefile(f));ck(closespace(sp));ck(tclose(ty))
print(json.dumps(dict(rows=rows,files=len(rows),values=sum(r['count'] for r in rows),descriptorBytes=sum(r['descriptorBytes'] for r in rows),logicalBytes=sum(v['bytes'] for r in rows for v in r['values'])),separators=(',',':')))
