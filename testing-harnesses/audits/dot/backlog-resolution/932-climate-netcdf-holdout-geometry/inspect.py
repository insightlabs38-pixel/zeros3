#!/usr/bin/env python3
"""Read-only HDF5 container acquisition on the two verified healthy public files.
No external plugins, links or dataset writes. HDF5 library is an independent oracle.
"""
import ctypes as C,pathlib,hashlib,math,json,struct,zlib
P=pathlib.Path(__file__).resolve().parent; corpus=P.parent/'arrays108/data'
L=C.CDLL('libhdf5_serial.so.310')
hid=C.c_int64;herr=C.c_int;u64=C.c_uint64;size=C.c_size_t;uint=C.c_uint
def bind(n,args,ret=herr):
 f=getattr(L,n);f.argtypes=args;f.restype=ret;return f
H5Fopen=bind('H5Fopen',[C.c_char_p,uint,hid],hid);H5Fclose=bind('H5Fclose',[hid])
H5PLset_loading_state=bind('H5PLset_loading_state',[uint]);assert H5PLset_loading_state(0)>=0
H5Oopen=bind('H5Oopen',[hid,C.c_char_p,hid],hid);H5Oclose=bind('H5Oclose',[hid]);H5Iget_type=bind('H5Iget_type',[hid])
H5Dopen2=bind('H5Dopen2',[hid,C.c_char_p,hid],hid);H5Dclose=bind('H5Dclose',[hid])
H5Dget_space=bind('H5Dget_space',[hid],hid);H5Dget_type=bind('H5Dget_type',[hid],hid);H5Dget_create_plist=bind('H5Dget_create_plist',[hid],hid)
H5Sclose=bind('H5Sclose',[hid]);H5Tclose=bind('H5Tclose',[hid]);H5Pclose=bind('H5Pclose',[hid])
H5Sget_simple_extent_ndims=bind('H5Sget_simple_extent_ndims',[hid]);H5Sget_simple_extent_dims=bind('H5Sget_simple_extent_dims',[hid,C.POINTER(u64),C.POINTER(u64)])
H5Tget_size=bind('H5Tget_size',[hid],size);H5Tget_class=bind('H5Tget_class',[hid]);H5Tget_order=bind('H5Tget_order',[hid])
H5Pget_layout=bind('H5Pget_layout',[hid]);H5Pget_chunk=bind('H5Pget_chunk',[hid,C.c_int,C.POINTER(u64)])
H5Pget_nfilters=bind('H5Pget_nfilters',[hid]);H5Pget_external_count=bind('H5Pget_external_count',[hid])
H5Pget_filter2=bind('H5Pget_filter2',[hid,uint,C.POINTER(uint),C.POINTER(size),C.POINTER(uint),size,C.c_char_p,C.POINTER(uint)])
H5Dget_num_chunks=bind('H5Dget_num_chunks',[hid,hid,C.POINTER(u64)])
H5Dget_chunk_info=bind('H5Dget_chunk_info',[hid,hid,u64,C.POINTER(u64),C.POINTER(uint),C.POINTER(u64),C.POINTER(u64)])
H5Dget_offset=bind('H5Dget_offset',[hid],u64)
H5Dread=bind('H5Dread',[hid,hid,hid,hid,hid,C.c_void_p])
CB=C.CFUNCTYPE(herr,hid,C.c_char_p,C.c_void_p,C.c_void_p)
H5Ovisit3=bind('H5Ovisit3',[hid,C.c_int,C.c_int,CB,C.c_void_p,uint])
rows=[]
for p in [corpus/'ersstv5.nc']:
 raw=p.read_bytes();fid=H5Fopen(str(p).encode(),0,0);assert fid>=0
 names=[];errors=[]
 @CB
 def visit(id,name,info,ctx):
  try:
   o=H5Oopen(fid,name,0);assert o>=0
   typ=H5Iget_type(o);H5Oclose(o)
   if typ==5:names.append(name)
   return 0
  except BaseException as e:errors.append(repr(e));return -1
 assert H5Ovisit3(fid,0,0,visit,None,1)>=0 and not errors,errors
 for name in names:
  d=H5Dopen2(fid,name,0);assert d>=0
  sp,ty,pl=H5Dget_space(d),H5Dget_type(d),H5Dget_create_plist(d);assert min(sp,ty,pl)>=0
  try:
   n=H5Sget_simple_extent_ndims(sp);assert 0<=n<=16
   dims=(u64*n)();assert H5Sget_simple_extent_dims(sp,dims,None)>=0
   w=H5Tget_size(ty);typ=H5Tget_class(ty);order=H5Tget_order(ty);count=math.prod(dims);layout=H5Pget_layout(pl)
   if typ not in (0,1) or count<1024 or w<=0 or count*w>128<<20:continue
   assert H5Pget_external_count(pl)==0
   nf=H5Pget_nfilters(pl);assert 0<=nf<=16
   filters=[]
   for i in range(nf):
    flags=uint();nel=size(64);params=(uint*64)();nm=C.create_string_buffer(128);cfg=uint()
    code=H5Pget_filter2(pl,i,C.byref(flags),C.byref(nel),params,128,nm,C.byref(cfg));assert code>=0 and nel.value<=64
    filters.append(dict(code=code,name=nm.value.decode(errors='replace'),params=list(params)[:nel.value]))
   row=dict(source=p.name,dataset=name.decode(),shape=list(dims),itemsize=w,typeclass=typ,order=order,layout=layout,filters=filters,logical=count*w)
   # Read only simple known built-in filters, no dynamic plugin code.
   if all(f['code'] in (1,2,3) for f in filters):
    out=C.create_string_buffer(count*w);assert H5Dread(d,ty,0,0,0,out)>=0
    row['logical_sha256']=hashlib.sha256(out).hexdigest()
   if layout==2:
    chunk=(u64*n)();assert H5Pget_chunk(pl,n,chunk)==n;row['chunk_shape']=list(chunk)
    N=u64();assert H5Dget_num_chunks(d,sp,C.byref(N))>=0 and N.value<100000
    spans=[]
    for i in range(N.value):
     coord=(u64*n)();mask=uint();addr=u64();ln=u64();assert H5Dget_chunk_info(d,sp,i,coord,C.byref(mask),C.byref(addr),C.byref(ln))>=0
     if ln.value==0:continue
     assert addr.value+ln.value<=len(raw)
     data=raw[addr.value:addr.value+ln.value]
     spans.append(dict(coord=list(coord),offset=addr.value,bytes=ln.value,mask=mask.value,sha256=hashlib.sha256(data).hexdigest()))
    row['chunks']=spans;row['physical_data_bytes']=sum(x['bytes'] for x in spans)
    row['physical_order_monotone']=all(a['offset']<=b['offset'] for a,b in zip(spans,spans[1:]))
   elif layout==1:
    offset=H5Dget_offset(d);row['offset']=offset
    if offset+count*w<=len(raw):row['physical_sha256']=hashlib.sha256(raw[offset:offset+count*w]).hexdigest()
   print(json.dumps({k:v for k,v in row.items() if k!='chunks'}))
   rows.append(row)
  finally:
   H5Pclose(pl);H5Tclose(ty);H5Sclose(sp);H5Dclose(d)
 H5Fclose(fid)
(P/'full-geometry.json').write_text(json.dumps(rows,indent=2)+'\n')
selected=[r for r in rows if r['dataset']=='sst'];assert len(selected)==1 and len(selected[0]['chunks'])==624
(P/'geometry.json').write_text(json.dumps(selected,indent=2)+'\n')
