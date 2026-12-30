"""Actual modern compact and dense groups with nested, duplicate hard-link, UTF-8 names."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
setbounds=api('H5Pset_libver_bounds',I,hid,I,I);creategroup=api('H5Gcreate2',hid,hid,C.c_char_p,hid,hid,hid);closegroup=api('H5Gclose',I,hid);order=api('H5Pset_link_creation_order',I,hid,U);charset=api('H5Pset_char_encoding',I,hid,I);hard=api('H5Lcreate_hard',I,hid,C.c_char_p,hid,C.c_char_p,hid,hid);soft=api('H5Lcreate_soft',I,C.c_char_p,hid,C.c_char_p,hid,hid)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[]
for label,count,tracked in [('compact',3,False),('dense',24,False),('dense-tracked',24,True)]:
 fn=label+'.h5';path=out/fn;ap=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(ap,2,2));fc=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fc,False));f=ck(createfile(str(path).encode(),2,fc,ap));ck(closeprop(fc));ck(closeprop(ap));gp=ck(createprop(glob('H5P_CLS_GROUP_CREATE_ID_g')));ck(track(gp,False));lc=ck(createprop(glob('H5P_CLS_LINK_CREATE_ID_g')));ck(charset(lc,1))
 if tracked:ck(order(gp,3))
 g=ck(creategroup(f,b'observations',lc,gp,0));nested=ck(creategroup(g,b'nested',lc,gp,0));ck(closegroup(nested));objects=[]
 for i in range(count):
  name=f'weather_{i:03d}' if i!=1 else '温度_δ';owner=g
  if i==2:owner=f;name='observations/nested/deep_signal'
  elif i==count-1 and label!='compact':name='weather_long_'+'x'*270
  shape=(13,19);ch=(8,16);arr=x[i*247:i*247+247].reshape(shape).astype('<u2').copy();arr.flat[0]=i;ty=glob('H5T_STD_U16LE_g');cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(chunk(cp,2,(HS*2)(*ch)));ck(szip(cp,32,8));sp=ck(createspace(2,(HS*2)(*shape),None));ds=ck(createds(owner,name.encode(),ty,sp,lc,cp,0));ck(write(ds,ty,0,0,0,C.c_void_p(arr.ctypes.data)));ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));objects.append((('observations/'+name) if owner==g else name,arr))
 ck(hard(g,b'weather_000',g,b'alias',lc,0));ck(soft(b'/observations/weather_000',g,b'soft_alias',lc,0));objects.append(('observations/alias',objects[0][1]));ck(closegroup(g));ck(closeprop(gp));ck(closeprop(lc));ck(closefile(f));data=path.read_bytes()
 f=ck(openfile(str(path).encode(),0,0));rr=[]
 for name,arr in objects:
  ty=glob('H5T_STD_U16LE_g');ds=ck(opends(f,name.encode(),0));cp=ck(getprop(ds));fl=U();nv=SZ(16);vals=(U*16)();nm=C.create_string_buffer(32);cfg=U();assert getfilter(cp,0,C.byref(fl),C.byref(nv),vals,len(nm),nm,C.byref(cfg))==4;params=list(vals)[:nv.value];restored=np.zeros_like(arr);ck(read(ds,ty,0,0,0,C.c_void_p(restored.ctypes.data)));assert restored.tobytes()==arr.tobytes();chunks=[]
  for r,c in itertools.product(range(0,13,8),range(0,19,16)):
   pos=(HS*2)(r,c);mask=U();off=HS();size=HS();ck(getinfo(ds,pos,C.byref(mask),C.byref(off),C.byref(size)));z=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,pos,C.byref(mask2),z));wire=z.raw;assert mask.value==mask2.value and wire==data[off.value:off.value+size.value];chunks.append(dict(coordinates=[r,c],offset=off.value,wireBytes=len(wire),wireSHA=sha(wire),mask=mask.value))
  rr.append(dict(path=name,shape=[13,19],chunk=[8,16],bits=16,params=params,chunks=chunks,valueSHA=sha(arr.tobytes())));ck(closeprop(cp));ck(closeds(ds))
 ck(closefile(f));rows.append(dict(file=fn,fileSHA=sha(data),fileBytes=len(data),tracked=tracked,datasets=rr,softLink='observations/soft_alias'))
print(json.dumps(dict(rows=rows,files=len(rows),datasets=sum(len(r['datasets']) for r in rows),chunks=sum(len(d['chunks']) for r in rows for d in r['datasets'])),separators=(',',':')))
