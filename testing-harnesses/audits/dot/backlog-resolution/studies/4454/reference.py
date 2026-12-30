"""Complete exact cross-container carrier from original GRIB + HDF5 metadata complements."""
import pathlib,sys,hashlib,json,math,zlib,ctypes as C,struct
import numpy as np
root=pathlib.Path(sys.argv[1]);roots={4443:pathlib.Path(sys.argv[2]),4451:pathlib.Path(sys.argv[3])};sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')])
s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index('libsz=C.CDLL'):s.index('rows=[]\nfor qi')].replace('P,C.POINTER(SZ),P,SZ,C.POINTER(Params)','C.c_void_p,C.POINTER(C.c_size_t),C.c_void_p,C.c_size_t,C.POINTER(Params)').replace("('options_mask',I),('bits_per_pixel',I),('pixels_per_block',I),('pixels_per_scanline',I)","('options_mask',C.c_int),('bits_per_pixel',C.c_int),('pixels_per_block',C.c_int),('pixels_per_scanline',C.c_int)").replace('f.restype=I','f.restype=C.c_int').replace('size=SZ(n)','size=C.c_size_t(n)'))
allq={n:json.load(open(f'studies/{n}/out/result.json'))['rows'] for n in roots}
def pack(q):return json.dumps(q,separators=(',',':'),sort_keys=True).encode()
def zip0(b):return zlib.compress(b,6)
rows=[]
for q in json.load(open('studies/4408/out/result.json'))['rows']:
 src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];w=q['width'];stride=1 if w<=8 else 2 if w<=16 else 3 if w<=24 else 4;raw,_=aec_call(src[q['wireOffset']:q['wireOffset']+q['wireBytes']],q['count']*stride,w,q['block'],q['rsi'],q['flags'],True);x=np.asarray([int.from_bytes(raw[i:i+stride],'big') for i in range(0,len(raw),stride)],dtype=np.uint32);assert sha(x.astype('>u4').tobytes())==q['codeSHA'];v=(np.ldexp(x.astype(np.float64),q['binary'])+q['ref'])*10.0**(-q['decimal']);assert sha(v.astype('>f8').tobytes())==q['valueSHA']
 files=[];sourceDescriptor=zip0(pack(q));sourceCarrier=zip0(src);allbytes=[src];ind=unique=0;uniqueChunks={};skeletons=[];descriptors=[]
 for study,qq in allq.items():
  for f in qq:
   if f['source']!=q['file']:continue
   data=(roots[study]/f['file']).read_bytes();assert sha(data)==f['fileSHA'];allbytes.append(data)
   typ=f.get('kind','U');dtype=np.dtype(('<' if f['endian']=='LE' else '>')+{'U':'u','I':'i','F':'f'}[typ]+str(f['bits']//8));shape=f['shape'];chunk=f['chunk'];a=np.zeros(math.prod(shape),dtype=dtype)
   a[:len(x)]=x if typ=='U' else v if typ=='F' else x.astype(np.int64)-(1<<(w-1));a=a.reshape(shape);assert sha(a.tobytes())==f['valueSHA']
   chunks=sorted(f['chunks'],key=lambda c:c['offset']);last=0;meta=bytearray()
   for c in chunks:
    off=c['offset'];n=c['wireBytes'];assert off>=last;meta.extend(data[last:off]);last=off+n
    wire=data[off:last];assert sha(wire)==c['wireSHA'];uniqueChunks.setdefault(c['wireSHA'],zip0(wire))
   meta.extend(data[last:]);desc=dict(file=f['file'],fileSHA=f['fileSHA'],size=len(data),study=study,kind=typ,bits=f['bits'],endian=f['endian'],shape=shape,chunk=chunk,params=f['params'],rows=[[c['row'],c['col'],c['offset'],c['wireBytes'],c['mask']] for c in chunks]);d=zip0(pack(desc));m=zip0(bytes(meta));descriptors.append(d);skeletons.append(m)
   restored=bytearray();off0=0;consumed=0;params=f['params'];p=Params(params[0],params[2],params[1],params[3])
   d0=json.loads(zlib.decompress(d));m0=zlib.decompress(m);assert d0==desc
   for r,c,off,n,mask in d0['rows']:
    gap=off-off0;restored.extend(m0[consumed:consumed+gap]);consumed+=gap
    t=np.zeros(chunk,dtype=dtype);sl=a[r:r+chunk[0],c:c+chunk[1]];t[:sl.shape[0],:sl.shape[1]]=sl;rr=t.tobytes()
    if mask&1:wire=rr
    else:
     status,b=szcall(rr,len(rr)*3+65536,p,False);assert status==0;wire=struct.pack('<I',len(rr))+b
    assert len(wire)==n
    restored.extend(wire);off0=off+n
   restored.extend(m0[consumed:]);assert bytes(restored)==data and sha(restored)==f['fileSHA']
   files.append(dict(file=f['file'],study=study,bytes=len(data),compressed=len(zip0(data)),metadataBytes=len(m),descriptorBytes=len(d),physicalPayload=sum(c['wireBytes'] for c in chunks),rawValues=sum(c['rawBytes'] for c in chunks)));ind+=len(m)+len(d)
 if not files:continue
 ordinary=sum(len(zip0(b)) for b in allbytes);combined=len(zip0(b''.join(allbytes)));dedup=sum(len(b) for b in uniqueChunks.values())+ind+len(sourceCarrier)
 carrier=len(sourceCarrier)+len(sourceDescriptor)+ind
 rows.append(dict(source=q['file'],sourceSHA=q['sourceSHA'],files=files,ordinary=ordinary,combined=combined,byteExactChunkDedup=dedup,sharedSourceCarrier=carrier,sourceBytes=len(sourceCarrier),sourceDescriptor=len(sourceDescriptor),original=sum(map(len,allbytes)),metadata=ind))
 print(q['file'],len(files),ordinary,carrier,file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,summary={k:sum(r[k] for r in rows) for k in ['ordinary','combined','byteExactChunkDedup','sharedSourceCarrier','original','metadata']}),separators=(',',':')))
