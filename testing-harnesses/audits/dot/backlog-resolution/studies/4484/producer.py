"""Actual legacy/modern HDF5 mixed filter pipeline and raw sparse chunk sources."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')]);s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
setbounds=api('H5Pset_libver_bounds',I,hid,I,I);deflate=api('H5Pset_deflate',I,hid,U);shuffle=api('H5Pset_shuffle',I,hid);fletcher=api('H5Pset_fletcher32',I,hid);scale=api('H5Pset_scaleoffset',I,hid,I,I);getnf=api('H5Pget_nfilters',I,hid);select=api('H5Sselect_hyperslab',I,hid,I,C.POINTER(HS),C.POINTER(HS),C.POINTER(HS),C.POINTER(HS));getspace=api('H5Dget_space',hid,hid);idx=api('H5Dget_chunk_index_type',I,hid,C.POINTER(I))
rows=[]
for qi,q in enumerate(json.load(open('studies/4408/out/result.json'))['rows'][:3]):
 src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];width=q['width'];stride=1 if width<=8 else 2
 raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*stride,width,q['block'],q['rsi'],q['flags'],True)
 x=np.asarray([int.from_bytes(raw[i:i+stride],'big') for i in range(0,len(raw),stride)],dtype=np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
 for modern in (False,True):
  for profile in ('raw-sparse','raw-dense','gzip','shuffle-gzip','shuffle-gzip-fletcher','fletcher-gzip','integer-scale-gzip'):
   shape=(65,89);ch=(8,16);endian='LE' if (qi+int(modern))%2==0 else 'BE';dtype=np.dtype(('<' if endian=='LE' else '>')+'u2');ty=glob(f'H5T_STD_U16{endian}_g');fn=f'{qi}-{"modern" if modern else "legacy"}-{profile}.h5';path=out/fn
   ap=ck(createprop(glob('H5P_CLS_FILE_ACCESS_ID_g')))
   if modern:ck(setbounds(ap,2,2))
   fc=ck(createprop(glob('H5P_CLS_FILE_CREATE_ID_g')));ck(track(fc,False));f=ck(createfile(str(path).encode(),2,fc,ap));ck(closeprop(fc));ck(closeprop(ap));cp=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(cp,False));ck(chunk(cp,2,(HS*2)(*ch)))
   if profile.startswith('shuffle'):ck(shuffle(cp))
   if profile.startswith('fletcher'):ck(fletcher(cp))
   if profile.startswith('integer-scale'):ck(scale(cp,2,0))
   if 'gzip' in profile:ck(deflate(cp,6))
   if profile.endswith('fletcher'):ck(fletcher(cp))
   sp=ck(createspace(2,(HS*2)(*shape),None));ds=ck(createds(f,b'weather',ty,sp,0,cp,0));arr=np.zeros(shape,dtype=dtype);coords=list(itertools.product(*[range(0,n,k) for n,k in zip(shape,ch)]));chosen=coords[::4] if profile=='raw-sparse' else coords
   for j,(r,c) in enumerate(chosen):
    ext=(min(ch[0],shape[0]-r),min(ch[1],shape[1]-c));n=math.prod(ext);v=x[(j*137)%(len(x)-n):(j*137)%(len(x)-n)+n].reshape(ext).astype(dtype);arr[r:r+ext[0],c:c+ext[1]]=v
    fs=ck(getspace(ds));ck(select(fs,0,(HS*2)(r,c),None,(HS*2)(1,1),(HS*2)(*ext)));ms=ck(createspace(2,(HS*2)(*ext),None));ck(write(ds,ty,ms,fs,0,C.c_void_p(v.ctypes.data)));ck(closespace(ms));ck(closespace(fs))
   ck(closeds(ds));ck(closespace(sp));ck(closeprop(cp));ck(closefile(f));data=path.read_bytes();f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'weather',0));cp=ck(getprop(ds));restored=np.zeros_like(arr);ck(read(ds,ty,0,0,0,C.c_void_p(restored.ctypes.data)));assert restored.tobytes()==arr.tobytes();nf=ck(getnf(cp));filters=[]
   for j in range(nf):
    fl=U();nv=SZ(64);vals=(U*64)();nm=C.create_string_buffer(64);cfg=U();fid=ck(getfilter(cp,j,C.byref(fl),C.byref(nv),vals,len(nm),nm,C.byref(cfg)));filters.append(dict(id=fid,flags=fl.value,params=list(vals)[:nv.value]))
   t=I();ck(idx(ds,C.byref(t)));chunks=[]
   for r,c in coords:
    pos=(HS*2)(r,c);mask=U();off=HS();size=HS();ck(getinfo(ds,pos,C.byref(mask),C.byref(off),C.byref(size)))
    if (r,c) not in chosen:assert size.value==0;continue
    z=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,pos,C.byref(mask2),z));wire=z.raw;assert mask.value==mask2.value and wire==data[off.value:off.value+size.value];exp=np.zeros(ch,dtype=dtype);sl=arr[r:r+ch[0],c:c+ch[1]];exp[:sl.shape[0],:sl.shape[1]]=sl;raw=exp.tobytes();chunks.append(dict(coordinates=[r,c],offset=off.value,wireBytes=len(wire),wireSHA=sha(wire),mask=mask.value,rawBytes=len(raw),rawSHA=sha(raw)))
   ck(closeprop(cp));ck(closeds(ds));ck(closefile(f));rows.append(dict(file=fn,fileSHA=sha(data),fileBytes=len(data),modern=modern,shape=list(shape),chunk=list(ch),bits=16,endian=endian,indexType=t.value,filters=filters,chunks=chunks,logicalChunks=len(coords),absent=len(coords)-len(chunks),valueSHA=sha(arr.tobytes())));print(fn,t.value,[f['id'] for f in filters],len(chunks),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),absent=sum(r['absent'] for r in rows)),separators=(',',':')))
