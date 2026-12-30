"""Original HDF5 compact/contiguous layout inventory via independent external API."""
import ctypes as C,json,pathlib,sys,hashlib,math
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index("h=C.CDLL"):s.index('rows=[]\nfor qi')])
getspace=api('H5Dget_space',hid,hid);getdims=api('H5Sget_simple_extent_dims',I,hid,C.POINTER(HS),C.POINTER(HS));gettype=api('H5Dget_type',hid,hid);closetype=api('H5Tclose',I,hid);typesize=api('H5Tget_size',SZ,hid);typeclass=api('H5Tget_class',I,hid);offset=api('H5Dget_offset',HS,hid);storage=api('H5Dget_storage_size',HS,hid);external=api('H5Pget_external_count',I,hid);layout=api('H5Pget_layout',I,hid)
rows=[];undef=(1<<64)-1
for q in json.load(open('studies/4494/out/result.json'))['rows']:
 if not q['otherLayouts']:continue
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];f=ck(openfile(str(root/q['file']).encode(),0,0))
 for c in q['otherLayouts']:
  ds=ck(opends(f,c['path'].encode(),0));cp=ck(getprop(ds));sp=ck(getspace(ds));ty=ck(gettype(ds));dims=(HS*32)();rank=ck(getdims(sp,dims,None));shape=list(dims)[:rank];elem=typesize(ty);cl=typeclass(ty);off=offset(ds);n=storage(ds);ext=ck(external(cp));kind=layout(cp);assert kind==c['layout']
  row=dict(file=q['file'],fileSHA=q['fileSHA'],path=c['path'],layout=kind,shape=shape,elementBytes=elem,typeClass=cl,externalFiles=ext,storageBytes=n,offset=None if off==undef else off)
  if ext:row['status']='external-held'
  elif n==0:row['status']='unallocated'
  elif cl in (0,1,3,6,7):
   raw=C.create_string_buffer(math.prod(shape)*elem);ck(read(ds,ty,0,0,0,raw));row['valueSHA']=sha(raw.raw);row['valueBytes']=len(raw.raw)
   if off!=undef:
    wire=b[off:off+n];assert len(wire)==n;row['wireSHA']=sha(wire);row['status']='exact-local-contiguous' if wire==raw.raw else 'physical-only'
   else:row['status']='compact-logical-read'
  else:row['status']='type-held'
  rows.append(row);ck(closetype(ty));ck(closespace(sp));ck(closeprop(cp));ck(closeds(ds))
 ck(closefile(f))
print(json.dumps(dict(rows=rows,files=len(set(x['file'] for x in rows))),separators=(',',':')))
