"""Exact GLB/glTF storage-view reference on upstream Khronos sample bytes."""
import bisect, hashlib,json, pathlib, random, struct, sys
import numpy as np
import zstandard as zstd
root=pathlib.Path(sys.argv[1])
def sha(x):return hashlib.sha256(x).hexdigest()
def no_duplicates(pairs):
 d={}
 for k,v in pairs:
  if k in d:raise ValueError('duplicate JSON member')
  d[k]=v
 return d
def j(b):return json.loads(b,object_pairs_hook=no_duplicates)
def integer(v):
 if type(v) is not int or v<0:raise ValueError('nonnegative integer')
 return v
def exact_span(b,o,n):
 o,n=integer(o),integer(n)
 if o>len(b) or n>len(b)-o:raise ValueError('span')
 return b[o:o+n]
def glb(b):
 if len(b)<20 or b[:4]!=b'glTF' or struct.unpack_from('<II',b,4)!=(2,len(b)):raise ValueError('GLB header')
 p=12;chunks=[]
 while p<len(b):
  if len(b)-p<8:raise ValueError('chunk header')
  n,t=struct.unpack_from('<II',b,p)
  if n%4 or n>len(b)-p-8:raise ValueError('chunk length')
  chunks.append((t,p+8,n));p+=8+n
 if not chunks or chunks[0][0]!=0x4e4f534a or sum(t==0x4e4f534a for t,o,n in chunks)!=1:raise ValueError('JSON chunk')
 bins=[(i,o,n) for i,(t,o,n) in enumerate(chunks) if t==0x004e4942]
 if len(bins)>1 or bins and bins[0][0]!=1:raise ValueError('BIN chunk')
 doc=j(exact_span(b,chunks[0][1],chunks[0][2]))
 return doc,chunks,(bins[0][1],bins[0][2]) if bins else None
width={5120:1,5121:1,5122:2,5123:2,5125:4,5126:4}
shapes={'SCALAR':(1,1),'VEC2':(1,2),'VEC3':(1,3),'VEC4':(1,4),'MAT2':(2,2),'MAT3':(3,3),'MAT4':(4,4)}
def geometry(a):
 c=width[a['componentType']];cols,rows=shapes[a['type']]
 colbytes=c*rows;colstride=(colbytes+3)&~3 if cols>1 else colbytes
 return c,cols,rows,colbytes,colstride,(cols-1)*colstride+colbytes,cols*colstride
def view(doc,buffers,i):
 v=doc['bufferViews'][integer(i)]
 if v.get('extensions',{}).get('EXT_meshopt_compression') or v.get('extensions',{}).get('KHR_meshopt_compression'):raise NotImplementedError('compressed bufferView')
 b=buffers[integer(v['buffer'])];o=integer(v.get('byteOffset',0));n=integer(v['byteLength'])
 return exact_span(b,o,n),o,v
def gather(v,off,n,stride,geom):
 c,cols,rows,cb,cs,tail,full=geom
 if n and (off>len(v) or (n-1)*stride+tail>len(v)-off):raise ValueError('accessor extent')
 return b''.join(v[off+i*stride+k*cs:off+i*stride+k*cs+cb] for i in range(n) for k in range(cols))
def oracle(v,off,n,stride,geom):
 c,cols,rows,cb,cs,tail,full=geom
 if not n:return b''
 # dtype opaque equal-width scalars, so preserve exact little-endian bit patterns.
 return np.ndarray((n,cols,rows),dtype=np.dtype('V'+str(c)),buffer=v,offset=off,strides=(stride,cs,c)).copy(order='C').tobytes()
def accessor(doc,buffers,a,rng):
 g=geometry(a);c,cols,rows,cb,cs,tail,full=g;logical=cols*cb;n=integer(a['count'])
 if n<=0 or n*logical>64<<20:raise ValueError('accessor bound')
 base=None
 if 'bufferView' in a:
  v,o,vdef=view(doc,buffers,a['bufferView']);off=integer(a.get('byteOffset',0));stride=integer(vdef.get('byteStride',full))
  if off%c or (o+off)%c or cols>1 and (o+off)%4 or stride<full or stride%c:raise ValueError('accessor alignment')
  if 'byteStride' in vdef and (stride<4 or stride>252 or stride%4):raise ValueError('explicit byteStride')
  b=gather(v,off,n,stride,g);ref=oracle(v,off,n,stride,g);assert b==ref
  base=(v,off,stride)
 else:
  if 'sparse' not in a:raise NotImplementedError('external semantic accessor')
  b=ref=bytes(n*logical)
 indices=[];values=b''
 if 'sparse' in a:
  s=a['sparse'];k=integer(s['count'])
  if k<=0 or k>n:raise ValueError('sparse count')
  si=s['indices'];sv=s['values'];v,oo,vd=view(doc,buffers,si['bufferView']);iw=width[si['componentType']]
  if si['componentType'] not in (5121,5123,5125) or 'byteStride'in vd or 'target'in vd:raise ValueError('sparse index geometry')
  io=integer(si.get('byteOffset',0))
  if (oo+io)%iw:raise ValueError('sparse index alignment')
  data=exact_span(v,io,k*iw);indices=[int.from_bytes(data[i:i+iw],'little') for i in range(0,len(data),iw)]
  if any(x>=n or i and x<=indices[i-1] for i,x in enumerate(indices)):raise ValueError('sparse index order')
  vv,vo,vd=view(doc,buffers,sv['bufferView']);off=integer(sv.get('byteOffset',0))
  if 'byteStride'in vd or 'target'in vd or (vo+off)%c or cols>1 and (vo+off)%4:raise ValueError('sparse value alignment')
  values=gather(vv,off,k,full,g);assert values==oracle(vv,off,k,full,g)
  out=bytearray(b)
  for i,index in enumerate(indices):out[index*logical:(index+1)*logical]=values[i*logical:(i+1)*logical]
  arr=np.frombuffer(ref,dtype=np.dtype('V'+str(logical))).copy();arr[np.array(indices)]=np.frombuffer(values,dtype=np.dtype('V'+str(logical)));ref=arr.tobytes();b=bytes(out);assert b==ref
 demand=0;calls=0;queries=0
 for _ in range(32):
  a0=rng.randrange(n);k=min(n-a0,rng.choice([1,2,4,16,64]))
  if base:
   v,off,stride=base;out=bytearray(gather(v,off+a0*stride,k,stride,g));demand+=(k-1)*stride+tail;calls+=1
  else:out=bytearray(k*logical)
  a1=bisect.bisect_left(indices,a0);b1=bisect.bisect_left(indices,a0+k)
  for i in range(a1,b1):
   off=(indices[i]-a0)*logical;out[off:off+logical]=values[i*logical:(i+1)*logical]
   demand+=full;calls+=1
  assert out==b[a0*logical:(a0+k)*logical];queries+=1
 return dict(sha=sha(b),bytes=len(b),elements=n,type=a['type'],component=a['componentType'],normalized=a.get('normalized',False),sparse=len(indices),stride=base[2] if base else 0,queries=queries,selectedLogicalBytes=demand,selectedCalls=calls)
def load_buffers(doc,model,binblob=None):
 buffers=[]
 for i,d in enumerate(doc.get('buffers',[])):
  n=integer(d['byteLength']);uri=d.get('uri')
  if uri is None:
   if i!=0 or binblob is None:raise NotImplementedError('unbound buffer')
   if len(binblob)<n or len(binblob)-n>3:raise ValueError('BIN extent')
   buffers.append(binblob[:n])
  else:
   # fixture manifest supplies named siblings; no remote URI retrieval,
   # arbitrary host paths, or interpretation of extensions.
   if '/' in uri or '\\' in uri or ':' in uri:raise NotImplementedError('external URI')
   p=root/(model+'--'+uri);b=p.read_bytes()
   if len(b)<n:raise ValueError('external buffer extent')
   buffers.append(b[:n])
 return buffers
rng=random.Random(4147);results=[];models={};partition={}
for p in sorted(root.glob('*--*')):
 model=p.name.split('--')[0]
 if p.suffix not in ('.glb','.gltf'):continue
 b=p.read_bytes()
 if p.suffix=='.glb':
  doc,chunks,binloc=glb(b);binblob=exact_span(b,*binloc) if binloc else None
  parts={0,len(b),12,*[q for t,o,n in chunks for q in (o-8,o,o+n)]}
 else:
  doc=j(b);parts={0,len(b)};binloc=None;binblob=None
 buffers=load_buffers(doc,model,binblob)
 aset=[]
 for a in doc.get('accessors',[]):
  try:aset.append(accessor(doc,buffers,a,rng))
  except NotImplementedError as e:aset.append({'opaque':str(e)})
 results.append(dict(name=p.name,sha=sha(b),sourceBytes=len(b),accessors=aset))
 models.setdefault(model,{})[p.suffix]=aset
 if binloc:
  start,n=binloc
  for v in doc.get('bufferViews',[]):
   if v['buffer']==0:
    o=integer(v.get('byteOffset',0));k=integer(v['byteLength']);exact_span(buffers[0],o,k);parts.update((start+o,start+o+k))
 partition[p.name]=parts
 for i,d in enumerate(doc.get('buffers',[])):
  if d.get('uri') is not None:
   name=model+'--'+d['uri'];pbin=root/name;content=pbin.read_bytes()
   parts=partition.setdefault(name,{0,len(content)})
   for v in doc.get('bufferViews',[]):
    if v['buffer']==i:
     o=integer(v.get('byteOffset',0));k=integer(v['byteLength']);exact_span(buffers[i],o,k);parts.update((o,o+k))
cross=[]
for name,r in models.items():
 if '.glb'in r and '.gltf'in r:
  a,b=r['.glb'],r['.gltf'];same=sum(x.get('sha')==y.get('sha') and 'sha'in x for x,y in zip(a,b));cross.append(dict(model=name,glb=len(a),gltf=len(b),sameOrdinal=same))
# Model exact physical decomposition, not a replacement serializer.
z=zstd.ZstdCompressor(level=3)
arms={}
for mode in ('whole','parts'):
 dictionary={};logical=0;dirbytes=0;totalphysical=0;occ=0;rows=[]
 for name,parts in sorted(partition.items()):
  b=(root/name).read_bytes();cuts=[0,len(b)] if mode=='whole' else sorted(parts);refs=[]
  for lo,hi in zip(cuts,cuts[1:]):
   if hi<=lo:continue
   x=b[lo:hi];h=sha(x);occ+=1
   if h not in dictionary:dictionary[h]=z.compress(x);totalphysical+=len(dictionary[h])+32+8
   refs.append((h,len(x)));dirbytes+=32+8;logical+=len(x)
  reconstructed=b''.join(zstd.ZstdDecompressor().decompress(dictionary[h]) for h,n in refs)
  assert reconstructed==b;dirbytes+=32+8+len(name.encode())
  rows.append(dict(name=name,bytes=len(b),segments=len(refs)))
 arms[mode]=dict(files=len(rows),occurrences=occ,unique=len(dictionary),logical=logical,objectFrameBytes=totalphysical,directoryBytes=dirbytes,total=totalphysical+dirbytes)
print(json.dumps(dict(sources=results,crossRepresentation=cross,arms=arms),indent=2,sort_keys=True))
