"""Read original upstream HDF5 SZIP fixture with HDF5 and independently prove original chunk geometry."""
import ctypes as C,hashlib,json,pathlib,sys,math
import numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
getspace=api('H5Dget_space',hid,hid);getdims=api('H5Sget_simple_extent_dims',I,hid,C.POINTER(HS),C.POINTER(HS))
gettype=api('H5Dget_type',hid,hid);closetype=api('H5Tclose',I,hid);typesize=api('H5Tget_size',SZ,hid);typeorder=api('H5Tget_order',I,hid);typeclass=api('H5Tget_class',I,hid);getchunk=api('H5Pget_chunk',I,hid,I,C.POINTER(HS));getnf=api('H5Pget_nfilters',I,hid)
rows=[]
for q in json.load(open('studies/4446/out/source.json')):
 path=root/q['file'];data=path.read_bytes();assert sha(data)==q['sha']
 f=ck(openfile(str(path).encode(),0,0));ds=ck(opends(f,b'dset_szip',0));p=ck(getprop(ds));s=ck(getspace(ds));ty=ck(gettype(ds))
 dims=(HS*16)();n=ck(getdims(s,dims,None));shape=list(dims)[:n];cs=(HS*16)();assert getchunk(p,16,cs)==n;chunksize=list(cs)[:n];bits=typesize(ty)*8;order=typeorder(ty);cl=typeclass(ty);assert n==2 and getnf(p)==1
 fl=U();nv=SZ(16);vals=(U*16)();name=C.create_string_buffer(32);cfg=U();assert getfilter(p,0,C.byref(fl),C.byref(nv),vals,len(name),name,C.byref(cfg))==4;params=list(vals)[:nv.value];assert len(params)==4
 size=math.prod(shape)*(bits//8);raw=C.create_string_buffer(size);ck(read(ds,ty,0,0,0,raw));arr=np.frombuffer(raw.raw,dtype=f'V{bits//8}').reshape(shape)
 chunks=[]
 for r in range(0,shape[0],chunksize[0]):
  for c in range(0,shape[1],chunksize[1]):
   loc=(HS*2)(r,c);mask=U();offset=HS();size=HS();ck(getinfo(ds,loc,C.byref(mask),C.byref(offset),C.byref(size)));dst=C.create_string_buffer(size.value);mask2=U();ck(readchunk(ds,0,loc,C.byref(mask2),dst));wire=dst.raw;assert mask2.value==mask.value and data[offset.value:offset.value+len(wire)]==wire
   nbytes=math.prod(chunksize)*(bits//8);expected=np.zeros(chunksize,dtype=arr.dtype);sl=arr[r:r+chunksize[0],c:c+chunksize[1]];expected[:sl.shape[0],:sl.shape[1]]=sl
   if mask.value&1:decoded=wire;exact=True;header=0
   else:
    header=int.from_bytes(wire[:4],'little');assert header==nbytes
    p0=Params(params[0],params[2],params[1],params[3]);status,decoded=szcall(wire[4:],nbytes,p0,True);assert status==0
    status,encoded=szcall(decoded,nbytes*3+65536,p0,False);assert status==0;exact=encoded==wire[4:]
   assert decoded==expected.tobytes()
   chunks.append(dict(row=r,col=c,offset=offset.value,wireBytes=len(wire),wireSHA=sha(wire),rawBytes=len(decoded),rawSHA=sha(decoded),mask=mask.value,header=header,externalExact=exact))
 rows.append(dict(file=q['file'],fileSHA=q['sha'],fileBytes=len(data),shape=shape,chunk=chunksize,bits=bits,endian='LE' if order==0 else 'BE',typeClass=cl,params=params,valueSHA=sha(raw.raw),chunks=chunks))
 ck(closetype(ty));ck(closespace(s));ck(closeprop(p));ck(closeds(ds));ck(closefile(f))
print(json.dumps(dict(version=version,rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),rawBytes=sum(c['rawBytes'] for r in rows for c in r['chunks']),exact=sum(c['externalExact'] for r in rows for c in r['chunks']),skipped=sum(bool(c['mask']&1) for r in rows for c in r['chunks'])),separators=(',',':')))
