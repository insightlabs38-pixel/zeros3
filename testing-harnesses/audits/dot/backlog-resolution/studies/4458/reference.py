"""Durable indexed, exact source-carrier prototype; on-disk random replay."""
import pathlib,sys,hashlib,json,math,zlib,ctypes as C,struct
import numpy as np
root=pathlib.Path(sys.argv[1]);roots={4443:pathlib.Path(sys.argv[2]),4451:pathlib.Path(sys.argv[3])};out=pathlib.Path(sys.argv[4]);out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4454/reference.py').read_text()
# Use the independently qualified pure producer/codec helper definitions only.
a=s[s.index("s=pathlib.Path('studies/4408"):s.index('rows=[]\nfor q in')];exec(a)
head=struct.Struct('>4sIIQQ32s');entry=struct.Struct('>QQ32s');pair=struct.Struct('>II')
def record(d,m):
 d=zip0(pack(d));m=zip0(m);return pair.pack(len(d),len(m))+d+m
def unpack_record(r):
 n,m=pair.unpack_from(r);assert pair.size+n+m==len(r);return json.loads(zlib.decompress(r[pair.size:pair.size+n])),zlib.decompress(r[pair.size+n:])
def read_record(f,off,n,digest):
 assert off>=0 and n>=pair.size;f.seek(off);b=f.read(n);assert len(b)==n and hashlib.sha256(b).digest()==digest
 return unpack_record(b)
def decode_source(q,src):
 assert sha(src)==q['sourceSHA'];width=q['width'];stride=1 if width<=8 else 2 if width<=16 else 3 if width<=24 else 4;wire=src[q['wireOffset']:q['wireOffset']+q['wireBytes']];assert sha(wire)==q['wireSHA'];raw,_=aec_call(wire,q['count']*stride,width,q['block'],q['rsi'],q['flags'],True);x=np.asarray([int.from_bytes(raw[i:i+stride],'big') for i in range(0,len(raw),stride)],dtype=np.uint32);assert sha(x.astype('>u4').tobytes())==q['codeSHA'];v=(np.ldexp(x.astype(np.float64),q['binary'])+q['ref'])*10.0**(-q['decimal']);assert sha(v.astype('>f8').tobytes())==q['valueSHA'];return x,v
def restore(desc,meta,q,x,v):
 dtype=np.dtype(('<' if desc['endian']=='LE' else '>')+{'U':'u','I':'i','F':'f'}[desc['kind']]+str(desc['bits']//8));shape=desc['shape'];chunk=desc['chunk'];arr=np.zeros(math.prod(shape),dtype=dtype);arr[:len(x)]=x if desc['kind']=='U' else v if desc['kind']=='F' else x.astype(np.int64)-(1<<(q['width']-1));arr=arr.reshape(shape)
 p=desc['params'];p0=Params(p[0],p[2],p[1],p[3]);restored=bytearray();off0=0;consumed=0
 for r,c,off,n,mask in desc['rows']:
  gap=off-off0;assert gap>=0 and consumed+gap<=len(meta);restored.extend(meta[consumed:consumed+gap]);consumed+=gap
  t=np.zeros(chunk,dtype=dtype);sl=arr[r:r+chunk[0],c:c+chunk[1]];t[:sl.shape[0],:sl.shape[1]]=sl;rr=t.tobytes()
  if mask&1:wire=rr
  else:
   status,b=szcall(rr,len(rr)*3+65536,p0,False);assert status==0;wire=struct.pack('<I',len(rr))+b
  assert len(wire)==n;restored.extend(wire);off0=off+n
 restored.extend(meta[consumed:]);assert len(restored)==desc['size'] and sha(restored)==desc['fileSHA'];return bytes(restored)
rows=[]
for qi,q in enumerate(json.load(open('studies/4408/out/result.json'))['rows']):
 src=(root/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];records=[];files=[]
 for study,qq in allq.items():
  for f in qq:
   if f['source']!=q['file']:continue
   data=(roots[study]/f['file']).read_bytes();assert sha(data)==f['fileSHA'];chunks=sorted(f['chunks'],key=lambda c:c['offset']);last=0;meta=bytearray()
   for c in chunks:
    off=c['offset'];n=c['wireBytes'];assert off>=last;meta.extend(data[last:off]);last=off+n;assert sha(data[off:last])==c['wireSHA']
   meta.extend(data[last:]);desc=dict(file=f['file'],fileSHA=f['fileSHA'],size=len(data),study=study,kind=f.get('kind','U'),bits=f['bits'],endian=f['endian'],shape=f['shape'],chunk=f['chunk'],params=f['params'],rows=[[c['row'],c['col'],c['offset'],c['wireBytes'],c['mask']] for c in chunks])
   records.append(record(desc,bytes(meta)));files.append((study,f['file'],f['fileSHA'],len(data)))
 if not records:continue
 source=record(q,src);directorySize=head.size+entry.size*len(records);sourceOff=directorySize;off=sourceOff+len(source)
 d=bytearray(head.pack(b'FSC1',1,len(records),sourceOff,len(source),hashlib.sha256(source).digest()))
 for r in records:d.extend(entry.pack(off,len(r),hashlib.sha256(r).digest()));off+=len(r)
 path=out/f'family-{qi}.fsc';blob=bytes(d)+source+b''.join(records);path.write_bytes(blob);directorySHA=sha(d);storedSHA=sha(blob)
 def open_directory(path,expected):
  f=path.open('rb');h=f.read(head.size);magic,version,n,so,sn,sd=head.unpack(h);assert magic==b'FSC1' and version==1 and 0<n<=64
  rest=f.read(entry.size*n);assert sha(h+rest)==expected;assert so==len(h)+len(rest)
  es=[entry.unpack_from(rest,i*entry.size) for i in range(n)];last=so+sn
  for offset,size,digest in es:assert offset==last and size>=pair.size;last+=size
  assert last==path.stat().st_size;return f,so,sn,sd,es
 f,so,sn,sd,es=open_directory(path,directorySHA);q0,src0=read_record(f,so,sn,sd);assert src0==src; x,v=decode_source(q0,src0);verified=[]
 # Nonsequential order proves index, not an implicit concatenation scanner.
 for i in sorted(range(len(es)),key=lambda i:(i*11)%len(es)):
  desc,meta=read_record(f,*es[i]);body=restore(desc,meta,q0,x,v);study,name,digest,n=files[i];assert desc['file']==name and desc['study']==study and len(body)==n and sha(body)==digest and body==(roots[study]/name).read_bytes();verified.append(dict(index=i,study=study,file=name,sha=digest,bytes=n,coldRecordBytes=es[i][1]+sn+directorySize))
 f.close()
 # Independent bounded proof control: corrupt one verified selected record,
 # and the expected digest must reject before decoding it.
 if not rows:
  a=bytearray(blob);a[es[0][0]]^=1;bad=out/'proof-control.tmp';bad.write_bytes(a)
  f,_,_,_,ee=open_directory(bad,directorySHA)
  try:
   try:read_record(f,*ee[0]);raise RuntimeError('unverified record accepted')
   except AssertionError:pass
  finally:f.close();bad.unlink()
 rows.append(dict(file=path.name,source=q['file'],sourceSHA=q['sourceSHA'],archiveBytes=len(blob),archiveSHA=storedSHA,directoryBytes=directorySize,directorySHA=directorySHA,sourceRecordBytes=len(source),verified=verified));print(path.name,len(blob),len(verified),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,totalBytes=sum(r['archiveBytes'] for r in rows),directoryBytes=sum(r['directoryBytes'] for r in rows),files=sum(len(r['verified']) for r in rows)),separators=(',',':')))
