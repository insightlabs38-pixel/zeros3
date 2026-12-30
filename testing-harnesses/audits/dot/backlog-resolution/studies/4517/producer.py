"""Weather-derived compact/contiguous files, scalar, rank, endian and allocation controls."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
setbounds=api('H5Pset_libver_bounds',I,hid,I,I);setlayout=api('H5Pset_layout',I,hid,I);offset=api('H5Dget_offset',HS,hid);storage=api('H5Dget_storage_size',HS,hid);setfill=api('H5Pset_fill_value',I,hid,hid,P);alloc=api('H5Pset_alloc_time',I,hid,I);createscalar=api('H5Screate',hid,I)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[];undef=(1<<64)-1
for modern,kind,endian,shape in itertools.product((0,1),(0,1),('LE','BE'),((),(37,),(19,23),(5,9,13))):
 for written in ((True,False) if kind==1 and shape==(19,23) else (True,)):
  name=f'm{modern}-l{kind}-{endian}-r{len(shape)}-w{int(written)}.h5';path=out/name;ty=glob(f'H5T_STD_U16{endian}_g');dtype=np.dtype(('<' if endian=='LE' else '>')+'u2');pfile=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(pfile,2,2) if modern else setbounds(pfile,0,1));fcpl=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fcpl,False));f=ck(createfile(str(path).encode(),2,fcpl,pfile));ck(closeprop(fcpl));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(setlayout(cp,kind));fill=np.array(713,dtype=dtype);ck(setfill(cp,ty,C.c_void_p(fill.ctypes.data)))
  if not written:ck(alloc(cp,2))
  sp=ck(createspace(len(shape),(HS*len(shape))(*shape),None) if shape else createscalar(0));ds=ck(createds(f,b'weather',ty,sp,0,cp,0));count=math.prod(shape);a=x[83:83+count].reshape(shape).astype(dtype) if written else np.full(shape,713,dtype=dtype)
  if written:ck(write(ds,ty,0,0,0,C.c_void_p(a.ctypes.data)))
  ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));ck(closefile(f));ck(closeprop(pfile))
  b=path.read_bytes();f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'weather',0));actual=np.empty_like(a);ck(read(ds,ty,0,0,0,C.c_void_p(actual.ctypes.data)));assert actual.tobytes()==a.tobytes()
  off=offset(ds);n=storage(ds);row=dict(file=name,fileSHA=sha(b),fileBytes=len(b),modern=bool(modern),layout=kind,shape=list(shape),elementBytes=2,written=written,offset=None if off==undef else off,storageBytes=n,valueSHA=sha(actual.tobytes()),valueBytes=actual.nbytes)
  if kind==1 and written:assert off!=undef and n==actual.nbytes and b[off:off+n]==actual.tobytes();row['wireSHA']=sha(b[off:off+n])
  if not written:assert off==undef and n==0
  ck(closeds(ds));ck(closefile(f));rows.append(row)
print(json.dumps(dict(rows=rows,files=len(rows),storedBytes=sum(r['storageBytes'] for r in rows),logicalBytes=sum(r['valueBytes'] for r in rows)),separators=(',',':')))
