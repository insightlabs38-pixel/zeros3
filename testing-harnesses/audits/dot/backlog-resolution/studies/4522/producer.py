"""External HDF5 v1.10 latest-layout physical index fixtures with real weather samples."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
select=api('H5Sselect_hyperslab',I,hid,I,C.POINTER(HS),C.POINTER(HS),C.POINTER(HS),C.POINTER(HS));getspace=api('H5Dget_space',hid,hid);setbounds=api('H5Pset_libver_bounds',I,hid,I,I);idx=api('H5Dget_chunk_index_type',I,hid,C.POINTER(I));userblock=api('H5Pset_userblock',I,hid,HS);setsizes=api('H5Pset_sizes',I,hid,SZ,SZ)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[];unlimited=(1<<64)-1
for label,shape,ch,maxdims,filtered in [
 ('single',(31,65),(31,65),(31,65),True),
 ('fixed-dense',(64,192),(8,16),(64,192),True),
 ('fixed-sparse',(512,256),(8,16),(512,256),True),
 ('fixed-paged',(1024,512),(8,16),(1024,512),True),
 ('extensible',(64,192),(8,16),(unlimited,192),True),
 ('btree2',(64,192),(8,16),(unlimited,unlimited),True),
 ('implicit',(64,192),(8,16),(64,192),False)]:
 for ub,offsize,lensize in ((0,4,8),(4096,4,8),(0,8,4),(4096,8,4)):
  if label=="extensible":continue # existing exact negative control
  endian='LE'
  rank=len(shape);ty=glob(f'H5T_STD_U16{endian}_g');dtype=np.dtype(('<' if endian=='LE' else '>')+'u2');fn=f'{label}-ub{ub}-o{offsize}-l{lensize}.h5';path=out/fn;pfile=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(pfile,2,2));fcpl=ck(createprop(glob("H5P_CLS_FILE_CREATE_ID_g")));ck(track(fcpl,False));ck(userblock(fcpl,ub));ck(setsizes(fcpl,offsize,lensize));f=ck(createfile(str(path).encode(),2,fcpl,pfile));ck(closeprop(fcpl));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(chunk(cp,rank,(HS*rank)(*ch)))
  if filtered:ck(szip(cp,32,8))
  else:
   alloc=api('H5Pset_alloc_time',I,hid,I);ck(alloc(cp,1))
  sp=ck(createspace(rank,(HS*rank)(*shape),(HS*rank)(*maxdims)));ds=ck(createds(f,b'weather',ty,sp,0,cp,0));arr=np.zeros(shape,dtype=dtype);allcoords=list(itertools.product(*[range(0,n,k) for n,k in zip(shape,ch)]));chosen=allcoords if label in ('single','fixed-dense','implicit') else allcoords[::max(1,len(allcoords)//24)]
  for j,coord in enumerate(chosen):
   extent=tuple(min(k,n-a) for a,n,k in zip(coord,shape,ch));sl=tuple(slice(a,a+n) for a,n in zip(coord,extent));count=math.prod(extent);start=(j*197)%(len(x)-count);v=x[start:start+count].reshape(extent).astype(dtype);arr[sl]=v
   fs=ck(getspace(ds));ones=(HS*rank)(*([1]*rank));ck(select(fs,0,(HS*rank)(*coord),None,ones,(HS*rank)(*extent)));ms=ck(createspace(rank,(HS*rank)(*extent),None));ck(write(ds,ty,ms,fs,0,C.c_void_p(v.ctypes.data)));ck(closespace(ms));ck(closespace(fs))
  ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));ck(closefile(f));ck(closeprop(pfile))
  with path.open('r+b') as uf:
   note=f'actual weather source {q["sourceSHA"]} fixture {fn}'.encode();uf.seek(0);uf.write((note+b'\n'+b'.'*ub)[:ub])
  data=path.read_bytes()
  f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'weather',0));cp=ck(getprop(ds));t=I();ck(idx(ds,C.byref(t)));params=[]
  if filtered:
   fl=U();nv=SZ(16);vals=(U*16)();nm=C.create_string_buffer(32);cfg=U();assert getfilter(cp,0,C.byref(fl),C.byref(nv),vals,len(nm),nm,C.byref(cfg))==4;params=list(vals)[:nv.value]
  restored=np.zeros_like(arr);ck(read(ds,ty,0,0,0,C.c_void_p(restored.ctypes.data)));assert restored.tobytes()==arr.tobytes();chunks=[]
  for coord in allcoords:
   pos=(HS*rank)(*coord);mask=U();off=HS();size=HS();ck(getinfo(ds,pos,C.byref(mask),C.byref(off),C.byref(size)))
   if coord not in chosen:assert size.value==0;continue
   assert size.value>0;z=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,pos,C.byref(mask2),z));wire=z.raw;assert mask.value==mask2.value and wire==data[off.value:off.value+size.value]
   chunks.append(dict(coordinates=list(coord),offset=off.value,wireBytes=len(wire),wireSHA=sha(wire),mask=mask.value))
  ck(closeprop(cp));ck(closeds(ds));ck(closefile(f));rows.append(dict(file=fn,fileSHA=sha(data),fileBytes=len(data),userblock=ub,offsetSize=offsize,lengthSize=lensize,shape=list(shape),chunk=list(ch),maxdims=list(maxdims),bits=16,filtered=filtered,params=params,indexType=t.value,logicalChunks=len(allcoords),absent=len(allcoords)-len(chunks),chunks=chunks,valueSHA=sha(restored.tobytes())));print(fn,t.value,len(chunks),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),absent=sum(r['absent'] for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
