"""Actual large modern dense HDF5 name/creation indexes with hard-linked datasets."""
import ctypes as C,hashlib,json,pathlib,sys,math
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')]);s=pathlib.Path('studies/4474/producer.py').read_text();exec(s[s.index('setbounds=api'):s.index('q=json.load')])
opengroup=api('H5Gopen2',hid,hid,C.c_char_p,hid);cbtype=C.CFUNCTYPE(I,hid,C.c_char_p,P,P);iterate=api('H5Literate2',I,hid,I,I,C.POINTER(HS),cbtype,P)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[]
for count,long in [(512,False)]:
 fn=f'dense-collision-{count}.h5';path=out/fn;ap=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(ap,2,2));fc=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fc,False));f=ck(createfile(str(path).encode(),2,fc,ap));ck(closeprop(fc));ck(closeprop(ap));gp=ck(createprop(glob('H5P_CLS_GROUP_CREATE_ID_g')));ck(track(gp,False));ck(order(gp,3));lc=ck(createprop(glob('H5P_CLS_LINK_CREATE_ID_g')));ck(charset(lc,1));g=ck(creategroup(f,b'observations',lc,gp,0));targets=[]
 ty=glob('H5T_STD_U16LE_g')
 for i in range(4):
  name=f'target{i}';arr=x[i*247:i*247+247].reshape(13,19).astype('<u2').copy();arr.flat[0]=i;cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(chunk(cp,2,(HS*2)(8,16)));ck(szip(cp,32,8));sp=ck(createspace(2,(HS*2)(13,19),None));ds=ck(createds(g,name.encode(),ty,sp,lc,cp,0));ck(write(ds,ty,0,0,0,C.c_void_p(arr.ctypes.data)));ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));targets.append((name,arr))
 aliases=[]
 for i in range(count):
  name=f'alias_{i:05d}_'+('温度' if i%9==0 else 'weather')+('_'+chr(97+i%26)*190 if long else '');target=i%4;ck(hard(g,targets[target][0].encode(),g,name.encode(),lc,0));aliases.append((name,target))
 for i,name in enumerate(json.load(open("studies/4480/out/collision.json"))["names"]):ck(hard(g,targets[i][0].encode(),g,name.encode(),lc,0));aliases.append((name,i))
 ck(closegroup(g));ck(closeprop(gp));ck(closeprop(lc));ck(closefile(f));data=path.read_bytes()
 f=ck(openfile(str(path).encode(),0,0));g=ck(opengroup(f,b'observations',0));enumerations=[]
 for index in (0,1):
  observed=[]
  @cbtype
  def callback(group,name,info,op):observed.append(name.decode('utf-8'));return 0
  at=HS();ck(iterate(g,index,0,C.byref(at),callback,None));expected=[n for n,_ in targets]+[n for n,_ in aliases]
  if index==0:expected=sorted(expected,key=lambda s:s.encode())
  assert observed==expected;enumerations.append(sha('\0'.join(observed).encode()))
 original=[]
 for i,(name,v) in enumerate(targets):
  ds=ck(opends(g,name.encode(),0));off=HS();sz=HS();mask=U();ck(getinfo(ds,(HS*2)(0,0),C.byref(mask),C.byref(off),C.byref(sz)));original.append(dict(name=name,offset=off.value,wireBytes=sz.value,wireSHA=sha(data[off.value:off.value+sz.value]),valueSHA=sha(v.tobytes())));ck(closeds(ds))
 rr=[]
 for name,i in aliases:
  ds=ck(opends(g,name.encode(),0));v=np.zeros_like(targets[i][1]);ck(read(ds,ty,0,0,0,C.c_void_p(v.ctypes.data)));assert sha(v.tobytes())==original[i]['valueSHA'];off=HS();sz=HS();mask=U();ck(getinfo(ds,(HS*2)(0,0),C.byref(mask),C.byref(off),C.byref(sz)));assert off.value==original[i]['offset'] and sz.value==original[i]['wireBytes'];rr.append(dict(name=name,target=i));ck(closeds(ds))
 ck(closegroup(g));ck(closefile(f));rows.append(dict(file=fn,fileSHA=sha(data),fileBytes=len(data),nameSHA=enumerations[0],creationSHA=enumerations[1],targets=original,aliases=rr))
print(json.dumps(dict(rows=rows,files=len(rows),links=sum(len(r['aliases'])+len(r['targets']) for r in rows),aliases=sum(len(r['aliases']) for r in rows)),separators=(',',':')))
