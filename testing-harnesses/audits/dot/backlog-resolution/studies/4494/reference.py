"""Original upstream valid HDF5 filter fixtures, actual physical and numeric logical evidence."""
import ctypes as C,pathlib,sys,json,hashlib,math
import numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')]);getspace=api('H5Dget_space',hid,hid);getdims=api('H5Sget_simple_extent_dims',I,hid,C.POINTER(HS),C.POINTER(HS));gettype=api('H5Dget_type',hid,hid);closetype=api('H5Tclose',I,hid);typesize=api('H5Tget_size',SZ,hid);typeorder=api('H5Tget_order',I,hid);typeclass=api('H5Tget_class',I,hid);getchunk=api('H5Pget_chunk',I,hid,I,C.POINTER(HS));getnf=api('H5Pget_nfilters',I,hid);layout=api('H5Pget_layout',I,hid);numchunks=api('H5Dget_num_chunks',I,hid,hid,C.POINTER(HS));chunkinfo=api('H5Dget_chunk_info',I,hid,hid,HS,C.POINTER(HS),C.POINTER(U),C.POINTER(HS),C.POINTER(HS));getfill=api('H5Pget_fill_value',I,hid,hid,P);getfillstatus=api('H5Pfill_value_defined',I,hid,C.POINTER(I));opengroup=api('H5Gopen2',hid,hid,C.c_char_p,hid);closegroup=api('H5Gclose',I,hid);cbtype=C.CFUNCTYPE(I,hid,C.c_char_p,P,P);iterate=api('H5Literate2',I,hid,I,I,C.POINTER(HS),cbtype,P);err=api('H5Eset_auto2',I,hid,P,P);ck(err(0,None,None))
rows=[]
for q in json.load(open('studies/4493/out/source.json')):
 path=root/q['file'];b=path.read_bytes();assert sha(b)==q['sha'];f=ck(openfile(str(path).encode(),0,0));datasets=[];opaque=[]
 def inspect(g,prefix,depth):
  if depth>4:return
  links=[]
  @cbtype
  def cb(group,name,info,op):
   typ=C.cast(info,C.POINTER(I)).contents.value
   if typ==0:links.append(name.decode())
   return 0
  at=HS();ck(iterate(g,0,0,C.byref(at),cb,None))
  for name in links:
   path=prefix+name;ds=opends(g,name.encode(),0)
   if ds<0:
    sub=opengroup(g,name.encode(),0)
    if sub>=0:inspect(sub,path+'/',depth+1);ck(closegroup(sub))
    continue
   cp=ck(getprop(ds));kind=layout(cp)
   if kind!=2:opaque.append(dict(path=path,layout=kind));ck(closeprop(cp));ck(closeds(ds));continue
   sp=ck(getspace(ds));ty=ck(gettype(ds));dims=(HS*32)();rank=ck(getdims(sp,dims,None));shape=list(dims)[:rank];ch=(HS*32)();assert getchunk(cp,32,ch)==rank;chunk=list(ch)[:rank];elem=typesize(ty);cl=typeclass(ty);order=typeorder(ty);nf=ck(getnf(cp));filters=[]
   for i in range(nf):
    flags=U();nv=SZ(256);val=(U*256)();nm=C.create_string_buffer(128);cfg=U();fid=ck(getfilter(cp,i,C.byref(flags),C.byref(nv),val,len(nm),nm,C.byref(cfg)));filters.append(dict(id=fid,flags=flags.value,params=list(val)[:nv.value],name=nm.value.decode(errors='replace')))
   size=math.prod(shape)*elem;arr=None;fill=None;rawStatus='opaque-type'
   if cl in (0,1) and size<=16<<20:
    raw=C.create_string_buffer(size);status=read(ds,ty,0,0,0,raw)
    if status>=0:
     arr=np.frombuffer(raw.raw,dtype=f'V{elem}').reshape(shape);rawStatus='exact-external-logical';st=I();ck(getfillstatus(cp,C.byref(st)))
     if st.value!=0:
      fv=C.create_string_buffer(elem)
      if getfill(cp,ty,fv)>=0:fill=fv.raw
    else:rawStatus='external-read-held'
   n=HS();ck(numchunks(ds,sp,C.byref(n)));cs=[]
   for j in range(n.value):
    coords=(HS*rank)();mask=U();off=HS();size=HS();ck(chunkinfo(ds,sp,j,coords,C.byref(mask),C.byref(off),C.byref(size)));coord=list(coords)
    w=b[off.value:off.value+size.value];assert len(w)==size.value
    z=C.create_string_buffer(size.value);mask2=U();status=readchunk(ds,0,coords,C.byref(mask2),z);assert status>=0 and mask2.value==mask.value and z.raw==w
    c=dict(coordinates=coord,offset=off.value,wireBytes=len(w),wireSHA=sha(w),mask=mask.value)
    if arr is not None:
     extent=[min(k,a-o) for o,a,k in zip(coord,shape,chunk)];sl=arr[tuple(slice(o,o+n) for o,n in zip(coord,extent))]
     if extent==chunk:raw=sl.tobytes()
     elif fill is not None:
      v=np.empty(chunk,dtype=arr.dtype);v[:]=np.frombuffer(fill,dtype=arr.dtype)[0];v[tuple(slice(0,n) for n in extent)]=sl;raw=v.tobytes()
     else:raw=None
     if raw is not None:c.update(rawSHA=sha(raw),rawBytes=len(raw),rawHex=raw.hex())
    cs.append(c)
   cs.sort(key=lambda c:c['coordinates']);datasets.append(dict(path=path,shape=shape,chunk=chunk,elementBytes=elem,typeClass=cl,order=order,filters=filters,logicalStatus=rawStatus,chunks=cs));ck(closetype(ty));ck(closespace(sp));ck(closeprop(cp));ck(closeds(ds))
 g=ck(opengroup(f,b'/',0));inspect(g,'',0);ck(closegroup(g));ck(closefile(f));rows.append(dict(file=q['file'],fileSHA=q['sha'],fileBytes=len(b),datasets=datasets,otherLayouts=opaque));print(q['file'],len(datasets),sum(len(d['chunks']) for d in datasets),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),datasets=sum(len(r['datasets']) for r in rows),chunks=sum(len(d['chunks']) for r in rows for d in r['datasets']),wireBytes=sum(c['wireBytes'] for r in rows for d in r['datasets'] for c in d['chunks'])),separators=(',',':')))
