"""Actual HDF5 external raw segment producer with explicit independent source identities."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools,os
import numpy as np
root=pathlib.Path(sys.argv[1]).absolute();out=pathlib.Path(sys.argv[2]).absolute();out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
setbounds=api('H5Pset_libver_bounds',I,hid,I,I);setext=api('H5Pset_external',I,hid,C.c_char_p,C.c_longlong,HS);getext=api('H5Pget_external',I,hid,U,SZ,C.c_char_p,C.POINTER(C.c_longlong),C.POINTER(HS));extcount=api('H5Pget_external_count',I,hid)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[];undef=(1<<64)-1
for modern,mode in itertools.product((0,1),('finite','unlimited','tailzero')):
 folder=out/f'm{modern}-{mode}';folder.mkdir(exist_ok=True);os.chdir(folder)
 for p in folder.glob('*.raw'):p.unlink()
 shape=(64,128);raw=x[:math.prod(shape)].reshape(shape).astype('<u2');logical=raw.nbytes;ty=glob('H5T_STD_U16LE_g')
 segments=[('a.raw',23,4201),('b.raw',47,9131),('a.raw',24000,logical-4201-9131+511)]
 if mode=='unlimited':segments[-1]=('c.raw',982,undef)
 pfile=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(pfile,2,2) if modern else setbounds(pfile,0,1));fcpl=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fcpl,False));f=ck(createfile(b'source.h5',2,fcpl,pfile));ck(closeprop(fcpl));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False))
 for name,off,n in segments:ck(setext(cp,name.encode(),off,n))
 sp=ck(createspace(2,(HS*2)(*shape),None));ds=ck(createds(f,b'weather',ty,sp,0,cp,0));ck(write(ds,ty,0,0,0,C.c_void_p(raw.ctypes.data)));ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));ck(closefile(f));ck(closeprop(pfile))
 # Explicitly shorter last raw file: external HDF5 read synthesizes zero past EOF.
 expected=bytearray(raw.tobytes())
 if mode=='tailzero':
  p=folder/'a.raw';new=p.stat().st_size-321
  with p.open('r+b') as fp:fp.truncate(new)
  expected[-321:]=b'\0'*321
 f=ck(openfile(b'source.h5',0,0));ds=ck(opends(f,b'weather',0));cp=ck(getprop(ds));assert extcount(cp)==len(segments);listed=[]
 for j,(name,off,n) in enumerate(segments):
  v=C.create_string_buffer(128);o=C.c_longlong();count=HS();ck(getext(cp,j,len(v),v,C.byref(o),C.byref(count)));assert (v.value.decode(),o.value,count.value)==(name,off,n);listed.append(dict(name=name,offset=off,reserved=n))
 restored=np.empty_like(raw);ck(read(ds,ty,0,0,0,C.c_void_p(restored.ctypes.data)));assert restored.tobytes()==expected;ck(closeprop(cp));ck(closeds(ds));ck(closefile(f))
 b=(folder/'source.h5').read_bytes();sources=[dict(name=p.name,bytes=p.stat().st_size,sha=sha(p.read_bytes())) for p in sorted(folder.glob('*.raw'))]
 rows.append(dict(folder=folder.name,fileSHA=sha(b),fileBytes=len(b),shape=list(shape),elementBytes=2,logicalBytes=logical,segments=listed,sources=sources,valueSHA=sha(expected),mode=mode,modern=bool(modern)))
print(json.dumps(dict(rows=rows,files=len(rows)),separators=(',',':')))
