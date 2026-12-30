"""Sparse actual extensible-array secondary and paged HDF5 producers without giant reads."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
select=api('H5Sselect_hyperslab',I,hid,I,C.POINTER(HS),C.POINTER(HS),C.POINTER(HS),C.POINTER(HS));getspace=api('H5Dget_space',hid,hid);setbounds=api('H5Pset_libver_bounds',I,hid,I,I);idx=api('H5Dget_chunk_index_type',I,hid,C.POINTER(I));numchunks=api('H5Dget_num_chunks',I,hid,hid,C.POINTER(HS));chunkinfo=api('H5Dget_chunk_info',I,hid,hid,HS,C.POINTER(HS),C.POINTER(U),C.POINTER(HS),C.POINTER(HS))
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[];U64=(1<<64)-1
for label,shape,ch,unlim,requested in [
 ('secondary',(1024,192),(8,16),0,[0,4,20,52,116,244,300,499,700,1012,1200,1535]),
 ('paged',(1200000,16),(8,16),0,[0,4,244,501,1012,4090,8192,32760,65530,131060,131064,132084,133108,149999]),
 ('swizzled',(16,600000),(8,8),1,[0,1,4,19,244,245,501,1012,4090,8192,32760,65530,131060,132084,133108,149999])]:
  rank=2;maxdims=list(shape);maxdims[unlim]=U64;grid=[(n+k-1)//k for n,k in zip(shape,ch)];logical=math.prod(grid);endian='BE' if unlim else 'LE';ty=glob(f'H5T_STD_U16{endian}_g');dtype=np.dtype(('<' if endian=='LE' else '>')+'u2');fn=label+'.h5';path=out/fn;pfile=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')));ck(setbounds(pfile,2,2));fcpl=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fcpl,False));f=ck(createfile(str(path).encode(),2,fcpl,pfile));ck(closeprop(fcpl));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(chunk(cp,rank,(HS*rank)(*ch)));ck(szip(cp,32,8));sp=ck(createspace(rank,(HS*rank)(*shape),(HS*rank)(*maxdims)));ds=ck(createds(f,b'weather',ty,sp,0,cp,0));chosen={}
  for j,i in enumerate(requested):
   assert i<logical;coords=divmod(i,grid[1-unlim]);coord=[0,0];coord[unlim]=coords[0]*ch[unlim];coord[1-unlim]=coords[1]*ch[1-unlim];coord=tuple(coord);extent=tuple(min(k,n-a) for a,n,k in zip(coord,shape,ch));count=math.prod(extent);start=(j*197)%(len(x)-count);v=x[start:start+count].reshape(extent).astype(dtype);v.flat[0]=j;chosen[coord]=v
   fs=ck(getspace(ds));ones=(HS*rank)(*([1]*rank));ck(select(fs,0,(HS*rank)(*coord),None,ones,(HS*rank)(*extent)));ms=ck(createspace(rank,(HS*rank)(*extent),None));ck(write(ds,ty,ms,fs,0,C.c_void_p(v.ctypes.data)));ck(closespace(ms));ck(closespace(fs))
  ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));ck(closefile(f));ck(closeprop(pfile));data=path.read_bytes()
  f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'weather',0));cp=ck(getprop(ds));t=I();ck(idx(ds,C.byref(t)));assert t.value==4;fl=U();nv=SZ(16);vals=(U*16)();nm=C.create_string_buffer(32);cfg=U();assert getfilter(cp,0,C.byref(fl),C.byref(nv),vals,len(nm),nm,C.byref(cfg))==4;params=list(vals)[:nv.value]
  fs=ck(getspace(ds));n=HS();ck(numchunks(ds,fs,C.byref(n)));assert n.value==len(chosen);chunks=[]
  enumerated=[]
  for j in range(n.value):
   coords=(HS*rank)();mask=U();off=HS();size=HS();ck(chunkinfo(ds,fs,j,coords,C.byref(mask),C.byref(off),C.byref(size)));enumerated.append(dict(coordinates=list(coords),offset=off.value,wireBytes=size.value,mask=mask.value))
  disagreements2=[]
  physical={}
  for c in enumerated:
   wire=data[c['offset']:c['offset']+c['wireBytes']];assert len(wire)==c['wireBytes']
   if c['mask']&1:decoded=wire
   else:
    p0=Params(params[0],params[2],params[1],params[3]);n0=int.from_bytes(wire[:4],'little');status,decoded=szcall(wire[4:],n0,p0,True);assert status==0
   physical.setdefault(sha(decoded),[]).append((c,wire))
  for coord in sorted(chosen):
   expected=chosen[coord];check=np.zeros_like(expected);sp2=ck(getspace(ds));ones=(HS*rank)(1,1);ck(select(sp2,0,(HS*rank)(*coord),None,ones,(HS*rank)(*expected.shape)));ms=ck(createspace(rank,(HS*rank)(*expected.shape),None));ck(read(ds,ty,ms,sp2,0,C.c_void_p(check.ctypes.data)));assert check.tobytes()==expected.tobytes(),(fn,coord,"logical read");ck(closespace(ms));ck(closespace(sp2))
   matches=physical[sha(expected.tobytes())];assert len(matches)==1,(fn,coord,"ambiguous raw identity");entry,wire=matches[0]
   coords=(HS*rank)(*coord);mask=U();off=HS();size=HS();ck(getinfo(ds,coords,C.byref(mask),C.byref(off),C.byref(size)))
   if size.value!=entry['wireBytes'] or off.value!=entry['offset'] or mask.value!=entry['mask']:
    disagreements2.append(dict(coordinates=list(coord),reportedOffset=off.value,reportedBytes=size.value,provenOffset=entry['offset'],provenBytes=entry['wireBytes']));assert unlim==1
   else:
    z=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,coords,C.byref(mask2),z));assert mask.value==mask2.value and z.raw==wire
   chunks.append(dict(coordinates=list(coord),offset=entry['offset'],wireBytes=len(wire),wireSHA=sha(wire),mask=entry['mask'],rawSHA=sha(expected.tobytes())))
  # Sample explicit absent positions; full unallocated dataset never materialized.
  for i in (2,3,logical//2):
   coords0=divmod(i,grid[1-unlim]);coord=[0,0];coord[unlim]=coords0[0]*ch[unlim];coord[1-unlim]=coords0[1]*ch[1-unlim]
   if tuple(coord) not in chosen:
    mask=U();off=HS();size=HS();ck(getinfo(ds,(HS*2)(*coord),C.byref(mask),C.byref(off),C.byref(size)));assert size.value==0 or unlim==1
  ck(closespace(fs));ck(closeprop(cp));ck(closeds(ds));ck(closefile(f));chunks.sort(key=lambda c:c['coordinates']);byoff={c["offset"]:c for c in chunks};assert {(c["offset"],c["wireBytes"],c["mask"]) for c in enumerated}=={(c["offset"],c["wireBytes"],c["mask"]) for c in chunks};disagree=[dict(enumerated=c["coordinates"],byCoordinate=byoff[c["offset"]]["coordinates"],offset=c["offset"]) for c in enumerated if c["coordinates"]!=byoff[c["offset"]]["coordinates"]];rows.append(dict(enumerationDisagreements=disagree,byCoordinateDisagreements=disagreements2,file=fn,fileSHA=sha(data),fileBytes=len(data),shape=list(shape),chunk=list(ch),maxdims=maxdims,bits=16,params=params,indexType=4,unlimited=unlim,logicalChunks=logical,absent=logical-len(chunks),chunks=chunks));print(fn,len(chunks),logical,file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),absent=sum(r['absent'] for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
