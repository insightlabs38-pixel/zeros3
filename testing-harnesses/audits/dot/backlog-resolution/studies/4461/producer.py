"""Actual multi-dataset legacy HDF5 sparse ranks, source code weather samples."""
import ctypes as C,hashlib,json,pathlib,sys,math,itertools
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')])
s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
select=api('H5Sselect_hyperslab',I,hid,I,C.POINTER(HS),C.POINTER(HS),C.POINTER(HS),C.POINTER(HS))
getspace=api('H5Dget_space',hid,hid)
q=json.load(open('studies/4408/out/result.json'))['rows'][1];src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];stride=2;raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*stride,q['width'],q['block'],q['rsi'],q['flags'],True);x=np.frombuffer(raw,dtype='>u2').astype(np.uint16);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
rows=[]
for fileidx in range(2):
 fn=f'ranked-sparse-{fileidx}.h5';path=out/fn;f=ck(createfile(str(path).encode(),2,0,0));objects=[]
 for i in range(22):
  sch=[((1024,),(128,)),((12,9,23),(4,3,11)),((3,4,5,24),(1,2,3,8)),((9,13),(4,9))][i%4];shape,chunkshape=sch;rank=len(shape);endian='LE' if (i+fileidx)%2==0 else 'BE';dtype=np.dtype(('<' if endian=='LE' else '>')+'u2');ty=glob(f'H5T_STD_U16{endian}_g');name=f'weather_{i:03d}'
  p=ck(createprop(glob('H5P_CLS_DATASET_CREATE_ID_g')));ck(track(p,False));ck(chunk(p,rank,(HS*rank)(*chunkshape)));ck(szip(p,32 if i%3 else 4,8));space=ck(createspace(rank,(HS*rank)(*shape),None));ds=ck(createds(f,name.encode(),ty,space,0,p,0));arr=np.zeros(shape,dtype=dtype);allcoords=list(itertools.product(*[range(0,n,k) for n,k in zip(shape,chunkshape)]));chosen=sorted(set([allcoords[0],allcoords[len(allcoords)//2],allcoords[-1]]))
  for j,coord in enumerate(chosen):
   extent=tuple(min(k,n-a) for a,n,k in zip(coord,shape,chunkshape));sl=tuple(slice(a,a+n) for a,n in zip(coord,extent));count=math.prod(extent);start=(fileidx*10000+i*137+j*97)%(len(x)-count);v=x[start:start+count].reshape(extent).astype(dtype);arr[sl]=v
   fs=ck(getspace(ds));ones=(HS*rank)(*([1]*rank));ck(select(fs,0,(HS*rank)(*coord),None,ones,(HS*rank)(*extent)));ms=ck(createspace(rank,(HS*rank)(*extent),None));ck(write(ds,ty,ms,fs,0,C.c_void_p(v.ctypes.data)));ck(closespace(ms));ck(closespace(fs))
  ck(closeds(ds));ck(closespace(space));ck(closeprop(p));objects.append((name,shape,chunkshape,ty,dtype,arr,allcoords,chosen))
 ck(closefile(f));data=path.read_bytes();f=ck(openfile(str(path).encode(),0,0));rr=[]
 for name,shape,chunkshape,ty,dtype,arr,allcoords,chosen in objects:
  rank=len(shape);ds=ck(opends(f,name.encode(),0));p=ck(getprop(ds));fl=U();nv=SZ(16);vals=(U*16)();nm=C.create_string_buffer(32);cfg=U();assert getfilter(p,0,C.byref(fl),C.byref(nv),vals,len(nm),nm,C.byref(cfg))==4;params=list(vals)[:nv.value]
  restored=np.zeros_like(arr);ck(read(ds,ty,0,0,0,C.c_void_p(restored.ctypes.data)));assert restored.tobytes()==arr.tobytes();chunks=[]
  for coord in allcoords:
   pos=(HS*rank)(*coord);mask=U();off=HS();size=HS();ck(getinfo(ds,pos,C.byref(mask),C.byref(off),C.byref(size)))
   if coord not in chosen:assert size.value==0;continue
   assert size.value>0;z=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,pos,C.byref(mask2),z));wire=z.raw;assert mask.value==mask2.value and wire==data[off.value:off.value+size.value]
   exp=np.zeros(chunkshape,dtype=dtype);extent=tuple(min(k,n-a) for a,n,k in zip(coord,shape,chunkshape));exp[tuple(slice(0,n) for n in extent)]=arr[tuple(slice(a,a+n) for a,n in zip(coord,extent))];raw=exp.tobytes()
   if mask.value&1:assert wire==raw
   else:
    assert int.from_bytes(wire[:4],'little')==len(raw);p0=Params(params[0],params[2],params[1],params[3]);status,v=szcall(wire[4:],len(raw),p0,True);assert status==0 and v==raw
   chunks.append(dict(coordinates=list(coord),offset=off.value,wireBytes=len(wire),wireSHA=sha(wire),mask=mask.value,rawSHA=sha(raw),rawBytes=len(raw)))
  rr.append(dict(name=name,shape=list(shape),chunk=list(chunkshape),bits=16,params=params,logicalChunks=len(allcoords),absentChunks=len(allcoords)-len(chunks),chunks=chunks,valueSHA=sha(restored.tobytes())))
  ck(closeprop(p));ck(closeds(ds))
 ck(closefile(f));rows.append(dict(file=fn,fileSHA=sha(data),fileBytes=len(data),datasets=rr))
print(json.dumps(dict(rows=rows,files=len(rows),datasets=sum(len(r['datasets']) for r in rows),chunks=sum(len(d['chunks']) for r in rows for d in r['datasets']),absent=sum(d['absentChunks'] for r in rows for d in r['datasets']),wireBytes=sum(c['wireBytes'] for r in rows for d in r['datasets'] for c in d['chunks'])),separators=(',',':')))
